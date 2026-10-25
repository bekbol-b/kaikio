package handlers

import (
	"context"
	"errors"
	"fmt"
	"html"
	"io"
	"log"
	"log/slog"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"kaikio/internal/catalog"
	"kaikio/internal/models"
)

// PageHandler serves a master's booking page, kaikio.com/<slug>, as the
// React app's index.html with the link preview tags (og:title and friends)
// filled in. Instagram, WhatsApp and Telegram don't run JavaScript, so
// without this every shared link looks the same.
type PageHandler struct {
	DB      *pgxpool.Pool
	Catalog *catalog.Service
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
		// Without the preview the page still works: the app loads the master itself.
		slog.ErrorContext(r.Context(), "page master", "err", err)
		io.WriteString(w, shell)
		return
	}
	services, err := h.Catalog.List(r.Context(), m.ID, true)
	if err != nil {
		slog.ErrorContext(r.Context(), "page services", "err", err)
		io.WriteString(w, shell)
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
			parts = append(parts, s.Name+" "+money(s.Price)+"\u00a0"+t.som)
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

// money groups thousands with a no-break space, like fmtMoney on the page:
// 1500 -> "1 500".
func money(n int) string {
	d := strconv.Itoa(n)
	for i := len(d) - 3; i > 0; i -= 3 {
		d = d[:i] + "\u00a0" + d[i:]
	}
	return d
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
	out := htmlLangRe.ReplaceAllLiteralString(shell, `<html lang="`+e(p.Lang)+`"`)
	out = titleRe.ReplaceAllLiteralString(out, "<title>"+e(p.Title)+"</title>")
	out = ogTagRe.ReplaceAllString(out, "")
	tags := fmt.Sprintf(`<meta name="description" content="%s" />
    <meta property="og:title" content="%s" />
    <meta property="og:description" content="%s" />
    <meta property="og:url" content="%s" />
  </head>`, e(p.Description), e(p.Title), e(p.Description), e(p.URL))
	return strings.Replace(out, "</head>", tags, 1)
}

// CachedShell fetches the app's index.html from url (the frontend
// container). Each call revalidates with If-None-Match, which is cheap on
// the local network: right after a deploy the new index.html points to new
// asset files, and an old copy would load scripts that no longer exist.
// If the frontend doesn't answer, the last copy is used.
func CachedShell(url string) func(ctx context.Context) (string, error) {
	var (
		mu   sync.Mutex
		body string
		etag string
	)
	client := &http.Client{Timeout: 3 * time.Second}
	// The lock guards only the copy, not the request: a slow frontend must
	// not make every page wait in line.
	cached := func() (string, string) {
		mu.Lock()
		defer mu.Unlock()
		return body, etag
	}
	return func(ctx context.Context) (string, error) {
		last, lastTag := cached()
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return "", err
		}
		if lastTag != "" {
			req.Header.Set("If-None-Match", lastTag)
		}
		resp, err := client.Do(req)
		if err != nil {
			if last != "" {
				return last, nil
			}
			return "", err
		}
		defer resp.Body.Close()
		switch resp.StatusCode {
		case http.StatusNotModified:
			return last, nil
		case http.StatusOK:
			b, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
			if err != nil {
				return "", err
			}
			mu.Lock()
			body, etag = string(b), resp.Header.Get("ETag")
			mu.Unlock()
			return string(b), nil
		default:
			if last != "" {
				return last, nil
			}
			return "", fmt.Errorf("GET %s: %s", url, resp.Status)
		}
	}
}
