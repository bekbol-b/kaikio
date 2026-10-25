package handlers

import (
	"net/http"
	"strconv"
	"testing"
	"time"
)

func TestShortName(t *testing.T) {
	for in, want := range map[string]string{
		"":                     "",
		"Бермет":               "Бермет",
		"  Айгерим  Касымова ": "Айгерим К.",
		"Aibek uulu Nurlan":    "Aibek u.",
	} {
		if got := shortName(in); got != want {
			t.Errorf("shortName(%q) = %q, want %q", in, got, want)
		}
	}
}

// Integration test of reviews; see testServer.
func TestReviews(t *testing.T) {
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
	var svc struct {
		ID int64 `json:"id"`
	}
	m.do("POST", "/api/master/services", map[string]any{"name": "Manicure", "price": 800, "duration_min": 60}, http.StatusCreated, &svc)

	type booking struct {
		ID           int64  `json:"id"`
		ClientToken  string `json:"client_token"`
		ReviewRating *int   `json:"review_rating"`
	}
	bishkek, _ := time.LoadLocation("Asia/Bishkek")
	// Visits the master noted by hand, daysAgo days back (negative: ahead).
	visit := func(daysAgo int, name string) booking {
		var b booking
		at := time.Now().In(bishkek).AddDate(0, 0, -daysAgo).Format(time.DateOnly) + "T12:00"
		m.do("POST", "/api/master/bookings", map[string]any{"service_id": svc.ID, "starts_at": at,
			"client_name": name, "client_phone": "+996 555 123 " + strconv.Itoa(200+daysAgo)}, http.StatusCreated, &b)
		return b
	}
	recent := visit(2, "Бермет Касымова")
	other := visit(3, "Нурия")
	third := visit(4, "Асель")
	old := visit(40, "Айгуль")
	ahead := visit(-2, "Динара")

	type clientPage struct {
		CanReview bool `json:"can_review"`
		Review    *struct {
			Rating int    `json:"rating"`
			Text   string `json:"text"`
			Author string `json:"author"`
			Reply  string `json:"reply"`
		} `json:"review"`
	}
	c := &apiClient{t: t, base: srv.URL}
	page := func(b booking) clientPage {
		var p clientPage
		c.do("GET", "/api/public/bookings/"+b.ClientToken, nil, http.StatusOK, &p)
		return p
	}
	review := func(b booking, rating int, text string, want int) clientPage {
		var p clientPage
		c.do("POST", "/api/public/bookings/"+b.ClientToken+"/review", map[string]any{"rating": rating, "text": text}, want, &p)
		return p
	}

	if p := page(recent); !p.CanReview || p.Review != nil {
		t.Fatalf("before review: %+v", p)
	}
	for _, b := range []booking{old, ahead} {
		if page(b).CanReview {
			t.Fatalf("booking %d should not be reviewable", b.ID)
		}
		review(b, 5, "", http.StatusConflict)
	}
	review(recent, 0, "", http.StatusBadRequest)
	review(recent, 6, "", http.StatusBadRequest)
	if p := review(recent, 5, "  Очень аккуратно, спасибо!  ", http.StatusCreated); p.CanReview || p.Review == nil ||
		p.Review.Text != "Очень аккуратно, спасибо!" || p.Review.Rating != 5 {
		t.Fatalf("after review: %+v", p)
	}
	review(recent, 1, "", http.StatusConflict)
	review(other, 2, "", http.StatusCreated)

	// The cabinet sees the rating on the booking and every review in full.
	var list []booking
	from := time.Now().AddDate(0, 0, -5).Format(time.DateOnly)
	m.do("GET", "/api/master/bookings?from="+from+"&to="+time.Now().Format(time.DateOnly), nil, http.StatusOK, &list)
	rated := 0
	for _, b := range list {
		if b.ReviewRating != nil {
			rated++
		}
	}
	if rated != 2 {
		t.Fatalf("bookings with a review = %d, want 2", rated)
	}
	type reviewItem struct {
		ID           int64      `json:"id"`
		Author       string     `json:"author"`
		ClientPhone  string     `json:"client_phone"`
		Reply        string     `json:"reply"`
		RepliedAt    *time.Time `json:"replied_at"`
		HiddenReason string     `json:"hidden_reason"`
		Text         string     `json:"text"`
		Rating       int        `json:"rating"`
	}
	var mine struct {
		Rating  RatingSummary `json:"rating"`
		Reviews []reviewItem  `json:"reviews"`
		More    bool          `json:"more"`
	}
	m.do("GET", "/api/master/reviews", nil, http.StatusOK, &mine)
	if mine.Rating.Average == nil || *mine.Rating.Average != 3.5 || mine.Rating.Count != 2 || len(mine.Reviews) != 2 || mine.More ||
		mine.Reviews[1].Author != "Бермет Касымова" || mine.Reviews[1].ClientPhone == "" {
		t.Fatalf("cabinet reviews = %+v", mine)
	}

	// The public page shows a short name and no phone.
	type publicPage struct {
		Rating  RatingSummary `json:"rating"`
		Reviews []reviewItem  `json:"reviews"`
	}
	var pub publicPage
	c.do("GET", "/api/public/masters/aiza-nails", nil, http.StatusOK, &pub)
	// Two reviews are too few for a public average.
	if pub.Rating.Count != 2 || pub.Rating.Average != nil || len(pub.Reviews) != 2 ||
		pub.Reviews[1].Author != "Бермет К." || pub.Reviews[1].ClientPhone != "" {
		t.Fatalf("public = %+v", pub)
	}

	// Reply, then hide with a reason: the page keeps the stars and the reason, not the words.
	path := "/api/master/reviews/" + strconv.FormatInt(mine.Reviews[1].ID, 10)
	var got reviewItem
	m.do("PATCH", path, map[string]any{"reply": " Спасибо! "}, http.StatusOK, &got)
	if got.Reply != "Спасибо!" || got.RepliedAt == nil || got.HiddenReason != "" {
		t.Fatalf("reply = %+v", got)
	}
	m.do("PATCH", path, map[string]any{"hidden_reason": "because"}, http.StatusBadRequest, nil)
	m.do("PATCH", path, map[string]any{"hidden_reason": "personal"}, http.StatusOK, &got)
	if got.Reply != "Спасибо!" || got.HiddenReason != "personal" || got.Text == "" {
		t.Fatalf("hide = %+v", got)
	}
	var all struct {
		Reviews []reviewItem `json:"reviews"`
		More    bool         `json:"more"`
	}
	c.do("GET", "/api/public/masters/aiza-nails/reviews", nil, http.StatusOK, &all)
	if len(all.Reviews) != 2 || all.More {
		t.Fatalf("public list = %+v", all)
	}
	if h := all.Reviews[1]; h.HiddenReason != "personal" || h.Rating != 5 || h.Text != "" || h.Author != "" || h.Reply != "" {
		t.Fatalf("public hidden review = %+v", h)
	}
	m.do("PATCH", path, map[string]any{"hidden_reason": ""}, http.StatusOK, &got)
	if got.HiddenReason != "" {
		t.Fatalf("shown again = %+v", got)
	}
	m.do("PATCH", path, map[string]any{"reply": ""}, http.StatusOK, &got)
	if got.Reply != "" || got.RepliedAt != nil {
		t.Fatalf("reply removed = %+v", got)
	}
	m.do("PATCH", path, map[string]any{"hidden_reason": "rude"}, http.StatusOK, nil)
	if p := page(recent); p.Review == nil || p.Review.Text == "" {
		t.Fatalf("client sees own hidden review: %+v", p)
	}

	// The third review brings the average to the page; the hidden one counts.
	review(third, 5, "", http.StatusCreated)
	c.do("GET", "/api/public/masters/aiza-nails", nil, http.StatusOK, &pub)
	if pub.Rating.Count != 3 || pub.Rating.Average == nil || *pub.Rating.Average != 4 {
		t.Fatalf("public rating = %+v", pub.Rating)
	}

	// Another master can't touch it.
	signUp("bermet@example.com", "bermet-hair").do("PATCH", path, map[string]any{"hidden_reason": ""}, http.StatusNotFound, nil)
}
