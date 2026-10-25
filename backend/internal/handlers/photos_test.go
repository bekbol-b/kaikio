package handlers

import (
	"bytes"
	"encoding/json"
	"image"
	"image/jpeg"
	"io"
	"mime/multipart"
	"net/http"
	"strconv"
	"testing"
)

func jpegOf(w, h int) []byte {
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, image.NewRGBA(image.Rect(0, 0, w, h)), nil); err != nil {
		panic(err)
	}
	return buf.Bytes()
}

// upload posts data as the multipart field "photo" and checks the status.
func (c *apiClient) upload(data []byte, wantStatus int) Photo {
	c.t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	part, err := mw.CreateFormFile("photo", "work.jpg")
	if err != nil {
		c.t.Fatal(err)
	}
	if _, err := part.Write(data); err != nil {
		c.t.Fatal(err)
	}
	if err := mw.Close(); err != nil {
		c.t.Fatal(err)
	}
	req, _ := http.NewRequest("POST", c.base+"/api/master/photos", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+c.token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != wantStatus {
		b, _ := io.ReadAll(resp.Body)
		c.t.Fatalf("upload: status %d, want %d (%s)", resp.StatusCode, wantStatus, b)
	}
	var p Photo
	if err := json.NewDecoder(resp.Body).Decode(&p); err != nil {
		c.t.Fatal(err)
	}
	return p
}

// Integration test of the master's photo gallery; see testServer.
func TestPhotos(t *testing.T) {
	srv := testServer(t)
	signUp := func(email, slug string) *apiClient {
		c := &apiClient{t: t, base: srv.URL}
		var auth struct {
			Token string `json:"token"`
		}
		c.do("POST", "/api/register", map[string]string{"email": email, "password": "nails-in-osh-2026"}, http.StatusCreated, &auth)
		c.token = auth.Token
		c.do("PUT", "/api/master", map[string]string{"slug": slug, "display_name": "Aiza"}, http.StatusCreated, nil)
		return c
	}
	m := signUp("aiza@example.com", "aiza-nails")

	first := m.upload(jpegOf(800, 600), http.StatusCreated)
	second := m.upload(jpegOf(600, 800), http.StatusCreated)
	if first.Width != 800 || first.Height != 600 || first.URL == "" {
		t.Fatalf("first = %+v", first)
	}
	m.upload([]byte("<svg onload=alert(1)>"), http.StatusBadRequest)
	m.upload(jpegOf(100, 100), http.StatusBadRequest)

	// The file is served as a JPEG that may be cached forever.
	resp, err := http.Get(srv.URL + first.URL)
	if err != nil {
		t.Fatal(err)
	}
	got, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || resp.Header.Get("Content-Type") != "image/jpeg" ||
		!bytes.Equal(got, jpegOf(800, 600)) || resp.Header.Get("Cache-Control") == "" {
		t.Fatalf("serve: %d %v", resp.StatusCode, resp.Header)
	}
	for _, bad := range []string{"/api/public/photos/../../etc/passwd", "/api/public/photos/photos/1/nope.jpg"} {
		if resp, _ := http.Get(srv.URL + bad); resp.StatusCode != http.StatusNotFound {
			t.Errorf("GET %s: %d", bad, resp.StatusCode)
		}
	}

	// Reordering needs every photo exactly once.
	var list []Photo
	m.do("PUT", "/api/master/photos/order", map[string]any{"ids": []int64{second.ID}}, http.StatusBadRequest, nil)
	m.do("PUT", "/api/master/photos/order", map[string]any{"ids": []int64{second.ID, second.ID}}, http.StatusBadRequest, nil)
	m.do("PUT", "/api/master/photos/order", map[string]any{"ids": []int64{second.ID, first.ID}}, http.StatusOK, &list)
	if len(list) != 2 || list[0].ID != second.ID {
		t.Fatalf("after reorder = %+v", list)
	}

	// Clients see the gallery in that order.
	var page struct {
		Photos []Photo `json:"photos"`
	}
	(&apiClient{t: t, base: srv.URL}).do("GET", "/api/public/masters/aiza-nails", nil, http.StatusOK, &page)
	if len(page.Photos) != 2 || page.Photos[0].ID != second.ID {
		t.Fatalf("public photos = %+v", page.Photos)
	}

	// Another master can neither delete nor reorder these photos.
	other := signUp("bermet@example.com", "bermet-hair")
	other.do("DELETE", "/api/master/photos/"+strconv.FormatInt(first.ID, 10), nil, http.StatusNotFound, nil)
	other.do("PUT", "/api/master/photos/order", map[string]any{"ids": []int64{first.ID, second.ID}}, http.StatusBadRequest, nil)

	// Deleting removes the file too.
	m.do("DELETE", "/api/master/photos/"+strconv.FormatInt(first.ID, 10), nil, http.StatusNoContent, nil)
	if resp, _ := http.Get(srv.URL + first.URL); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("deleted photo still served: %d", resp.StatusCode)
	}

	// At most 20 photos.
	for i := 1; i < maxPhotos; i++ {
		m.upload(jpegOf(300, 300), http.StatusCreated)
	}
	m.upload(jpegOf(300, 300), http.StatusConflict)
}
