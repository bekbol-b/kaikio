package handlers

import (
	"context"
	"errors"
	"fmt"
	"html"
	"io"
	"log"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"kaikio/internal/models"
)

// PageHandler serves a master's booking page, kaikio.com/<slug>, as the
// React app's index.html with the link preview tags (og:title and friends)
// filled in. Instagram, WhatsApp and Telegram don't run JavaScript, so
// without this every shared link looks the same.
type PageHandler struct {
	DB *pgxpool.Pool
	// Shell returns the app's built index.html.
	Shell func(ctx context.Context) (string, error)
	// PublicURL is the client site, e.g. https://kaikio.com.
	PublicURL string
}

func NewPageHandler(db *pgxpool.Pool, shell func(ctx context.Context) (string, error), publicURL string) *PageHandler {
	return &PageHandler{DB: db, Shell: shell, PublicURL: strings.TrimRight(publicURL, "/")}
}

// MasterPage answers 404 for an unknown or hidden master, still with the app
// inside, so the visitor sees the app's own "not found" screen.
func (h *PageHandler) MasterPage(w http.ResponseWriter, r *http.Request) {
	shell, err := h.Shell(r.Context())
	if err != nil {
		// nginx falls back to the static index.html on a 502.
		log.Printf("page shell: %v", err)
		http.Error(w, "app shell unavailable", http.StatusBadGateway)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")

	m, err := masterBySlug(r.Context(), h.DB, r.PathValue("slug"))
	if errors.Is(err, pgx.ErrNoRows) {
		w.WriteHeader(http.StatusNotFound)
		io.WriteString(w, shell)
		return
	}
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	services, err := listServices(r.Context(), h.DB, m.ID, true)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	io.WriteString(w, withPreview(shell, preview(m, services, h.PublicURL)))
}

type pagePreview struct {
	Lang, Title, Description, URL string
}

var previewTexts = map[string]struct{ book, som string }{
	"ky": {"онлайн жазылуу", "сом"},
	"ru": {"запись онлайн", "сом"},
	"en": {"book online", "som"},
}

// preview builds the preview in the master's language: the name, then the
// bio, or the first services with prices when there is no bio.
func preview(m *models.Master, services []models.Service, publicURL string) pagePreview {
	t, ok := previewTexts[m.Locale]
	if !ok {
		t = previewTexts["ru"]
	}
	desc := strings.Join(strings.Fields(m.Bio), " ")
	if desc == "" {
		var parts []string
		for i, s := range services {
			if i == 3 {
				parts = append(parts, "…")
				break
			}
			parts = append(parts, fmt.Sprintf("%s %d %s", s.Name, s.Price, t.som))
		}
		desc = strings.Join(parts, " · ")
	}
	if desc == "" {
		desc = m.Address
	}
	return pagePreview{
		Lang:        m.Locale,
		Title:       m.DisplayName + " — " + t.book,
		Description: truncate(desc, 200),
		URL:         publicURL + "/" + m.Slug,
	}
}

func truncate(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	r := []rune(s)
	return strings.TrimSpace(string(r[:n-1])) + "…"
}

var (
	htmlLangRe = regexp.MustCompile(`<html lang="[^"]*"`)
	titleRe    = regexp.MustCompile(`<title>[^<]*</title>`)
	ogTagRe    = regexp.MustCompile(`\s*<meta (property="og:(title|description|url)"|name="description") content="[^"]*"\s*/?>`)
)

// withPreview swaps the generic tags in index.html for the master's. The
// tags it drops are added back right before </head>.
func withPreview(shell string, p pagePreview) string {
	e := html.EscapeString
	out := htmlLangRe.ReplaceAllString(shell, `<html lang="`+e(p.Lang)+`"`)
	out = titleRe.ReplaceAllString(out, "<title>"+e(p.Title)+"</title>")
	out = ogTagRe.ReplaceAllString(out, "")
	tags := fmt.Sprintf(`<meta name="description" content="%s" />
    <meta property="og:title" content="%s" />
    <meta property="og:description" content="%s" />
    <meta property="og:url" content="%s" />
  </head>`, e(p.Description), e(p.Title), e(p.Description), e(p.URL))
	return strings.Replace(out, "</head>", tags, 1)
}

// CachedShell fetches the app's index.html from url (the frontend
// container) and keeps it for ttl, so a new frontend build shows up within
// ttl and the page still works for a while if the frontend restarts.
func CachedShell(url string, ttl time.Duration) func(ctx context.Context) (string, error) {
	var (
		mu      sync.Mutex
		body    string
		fetched time.Time
	)
	client := &http.Client{Timeout: 5 * time.Second}
	return func(ctx context.Context) (string, error) {
		mu.Lock()
		defer mu.Unlock()
		if body != "" && time.Since(fetched) < ttl {
			return body, nil
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return "", err
		}
		resp, err := client.Do(req)
		if err == nil && resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			err = fmt.Errorf("GET %s: %s", url, resp.Status)
		}
		if err != nil {
			if body != "" {
				return body, nil // a stale shell beats no page
			}
			return "", err
		}
		defer resp.Body.Close()
		b, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		if err != nil {
			return "", err
		}
		body, fetched = string(b), time.Now()
		return body, nil
	}
}
