package handlers

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg" // registers the decoders image.DecodeConfig needs
	_ "image/png"
	"io"
	"log"
	"net/http"
	"os"
	"path"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"

	"kaikio/internal/httpx"
)

const (
	maxPhotos = 20
	// The cabinet shrinks photos to 1600px JPEG before upload, which is a few
	// hundred KB; the limit leaves room for a phone that sends the original.
	maxPhotoBytes = 8 << 20
	maxPhotoSide  = 6000
	minPhotoSide  = 200
)

// Photo is one picture of the master's work.
type Photo struct {
	ID     int64  `json:"id"`
	URL    string `json:"url"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

func photoURL(key string) string { return "/api/public/photos/" + key }

func listPhotos(ctx context.Context, db interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}, masterID int64) ([]Photo, error) {
	rows, err := db.Query(ctx, `SELECT id, storage_key, width, height FROM master_photos
		WHERE master_id = $1 ORDER BY sort_order, id`, masterID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Photo{}
	for rows.Next() {
		var p Photo
		var key string
		if err := rows.Scan(&p.ID, &key, &p.Width, &p.Height); err != nil {
			return nil, err
		}
		p.URL = photoURL(key)
		out = append(out, p)
	}
	return out, rows.Err()
}

func (h *MasterHandler) ListPhotos(w http.ResponseWriter, r *http.Request) {
	m := h.current(w, r)
	if m == nil {
		return
	}
	photos, err := listPhotos(r.Context(), h.DB, m.ID)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	httpx.JSON(w, http.StatusOK, photos)
}

// UploadPhoto takes one JPEG or PNG as the multipart field "photo" and adds
// it at the end of the gallery.
func (h *MasterHandler) UploadPhoto(w http.ResponseWriter, r *http.Request) {
	m := h.current(w, r)
	if m == nil {
		return
	}
	ctx := r.Context()
	var count int
	if err := h.DB.QueryRow(ctx, `SELECT count(*) FROM master_photos WHERE master_id = $1`, m.ID).Scan(&count); err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	if count >= maxPhotos {
		httpx.Error(w, r, http.StatusConflict, "photos_limit")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxPhotoBytes+64<<10)
	file, _, err := r.FormFile("photo")
	var tooBig *http.MaxBytesError
	if errors.As(err, &tooBig) {
		httpx.Error(w, r, http.StatusRequestEntityTooLarge, "photo_too_big")
		return
	}
	if err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "photo_invalid")
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxPhotoBytes+1))
	if err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "photo_invalid")
		return
	}
	if len(data) > maxPhotoBytes {
		httpx.Error(w, r, http.StatusRequestEntityTooLarge, "photo_too_big")
		return
	}
	// Trust the bytes, not the file name or the header the browser sent.
	ext := map[string]string{"image/jpeg": "jpg", "image/png": "png"}[http.DetectContentType(data)]
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if ext == "" || err != nil || cfg.Width < minPhotoSide || cfg.Height < minPhotoSide ||
		cfg.Width > maxPhotoSide || cfg.Height > maxPhotoSide {
		httpx.Error(w, r, http.StatusBadRequest, "photo_invalid")
		return
	}

	key := fmt.Sprintf("photos/%d/%s.%s", m.ID, newToken()[:24], ext)
	if err := h.Photos.Put(ctx, key, bytes.NewReader(data)); err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	p := Photo{URL: photoURL(key), Width: cfg.Width, Height: cfg.Height}
	err = h.insertPhoto(ctx, m.ID, key, &p)
	if err != nil {
		if err := h.Photos.Delete(ctx, key); err != nil {
			log.Printf("photos: removing %s after a failed insert: %v", key, err)
		}
		if errors.Is(err, errPhotosLimit) {
			httpx.Error(w, r, http.StatusConflict, "photos_limit")
			return
		}
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	httpx.JSON(w, http.StatusCreated, p)
}

var errPhotosLimit = errors.New("photos limit reached")

// insertPhoto adds the photo last. The master row is locked so that two
// uploads at once can't both pass the limit.
func (h *MasterHandler) insertPhoto(ctx context.Context, masterID int64, key string, p *Photo) error {
	tx, err := h.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var count int
	err = tx.QueryRow(ctx, `SELECT (SELECT count(*) FROM master_photos WHERE master_id = $1)
		FROM masters WHERE id = $1 FOR UPDATE`, masterID).Scan(&count)
	if err != nil {
		return err
	}
	if count >= maxPhotos {
		return errPhotosLimit
	}
	err = tx.QueryRow(ctx, `INSERT INTO master_photos (master_id, storage_key, width, height, sort_order)
		VALUES ($1, $2, $3, $4, (SELECT COALESCE(max(sort_order), -1) + 1 FROM master_photos WHERE master_id = $1))
		RETURNING id`, masterID, key, p.Width, p.Height).Scan(&p.ID)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (h *MasterHandler) DeletePhoto(w http.ResponseWriter, r *http.Request) {
	m := h.current(w, r)
	if m == nil {
		return
	}
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	var key string
	err := h.DB.QueryRow(r.Context(), `DELETE FROM master_photos WHERE id = $1 AND master_id = $2 RETURNING storage_key`,
		id, m.ID).Scan(&key)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Error(w, r, http.StatusNotFound, "photo_not_found")
		return
	}
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	// The row is gone, so a file left behind is only wasted space.
	if err := h.Photos.Delete(r.Context(), key); err != nil {
		log.Printf("photos: removing %s: %v", key, err)
	}
	w.WriteHeader(http.StatusNoContent)
}

// OrderPhotos sets the gallery order; ids must list every photo of the master once.
func (h *MasterHandler) OrderPhotos(w http.ResponseWriter, r *http.Request) {
	m := h.current(w, r)
	if m == nil {
		return
	}
	var req struct {
		IDs []int64 `json:"ids"`
	}
	if err := httpx.Decode(r, &req); err != nil {
		httpx.Error(w, r, http.StatusBadRequest, "invalid_body")
		return
	}
	ctx := r.Context()
	tx, err := h.DB.Begin(ctx)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	defer tx.Rollback(ctx)
	// The array position becomes the order; a missing, foreign or repeated id fails the check below.
	tag, err := tx.Exec(ctx, `UPDATE master_photos p SET sort_order = o.pos
		FROM unnest($2::bigint[]) WITH ORDINALITY AS o(id, pos)
		WHERE p.id = o.id AND p.master_id = $1`, m.ID, req.IDs)
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	var total int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM master_photos WHERE master_id = $1`, m.ID).Scan(&total); err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	seen := map[int64]bool{}
	for _, id := range req.IDs {
		seen[id] = true
	}
	if int(tag.RowsAffected()) != total || len(req.IDs) != total || len(seen) != total {
		httpx.Error(w, r, http.StatusBadRequest, "invalid_body")
		return
	}
	if err := tx.Commit(ctx); err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	h.ListPhotos(w, r)
}

// ServePhoto serves a stored photo. Keys are random and never reused, so
// browsers and Cloudflare may cache them for good.
func (h *PublicHandler) ServePhoto(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	f, err := h.Photos.Open(r.Context(), key)
	if errors.Is(err, os.ErrNotExist) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		httpx.Error(w, r, http.StatusInternalServerError, "internal")
		return
	}
	defer f.Close()
	w.Header().Set("Content-Type", map[string]string{".jpg": "image/jpeg", ".png": "image/png"}[path.Ext(key)])
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeContent(w, r, "", time.Time{}, f)
}
