package imdb

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// ─── helpers ────────────────────────────────────────────────────────────────

func newTestClient(srv *httptest.Server) *Client {
	cfg := DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0 // no pacing in tests
	cfg.Retries = 0
	return NewClient(cfg)
}

func serve(t *testing.T, body string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(body))
	}))
}

// ─── scaffolded client tests ─────────────────────────────────────────────────

func TestGet(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Error("request carried no User-Agent")
		}
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()

	cfg := DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0
	c := NewClient(cfg)

	body, err := c.get(context.Background(), srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "ok" {
		t.Errorf("body = %q, want %q", body, "ok")
	}
}

func TestGetRetriesOn503(t *testing.T) {
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte("recovered"))
	}))
	defer srv.Close()

	cfg := DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0
	cfg.Retries = 5
	c := NewClient(cfg)

	start := time.Now()
	body, err := c.get(context.Background(), srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "recovered" {
		t.Errorf("body = %q after retries", body)
	}
	if hits != 3 {
		t.Errorf("server saw %d hits, want 3", hits)
	}
	if time.Since(start) < 500*time.Millisecond {
		t.Error("retries did not back off")
	}
}

// ─── mock HTML snippets ───────────────────────────────────────────────────

const chartHTML = `<!DOCTYPE html><html><head>
<script type="application/ld+json">
{
  "@type": "ItemList",
  "itemListElement": [
    {
      "@type": "ListItem",
      "position": 1,
      "item": {
        "@type": "Movie",
        "@id": "https://www.imdb.com/title/tt0111161/",
        "name": "The Shawshank Redemption",
        "description": "Two imprisoned men bond.",
        "aggregateRating": {"ratingValue": 9.3, "ratingCount": 2800000},
        "genre": ["Drama"]
      }
    },
    {
      "@type": "ListItem",
      "position": 2,
      "item": {
        "@type": "Movie",
        "@id": "https://www.imdb.com/title/tt0068646/",
        "name": "The Godfather",
        "description": "Mafia patriarch.",
        "aggregateRating": {"ratingValue": 9.2, "ratingCount": 1900000},
        "genre": ["Crime","Drama"]
      }
    }
  ]
}
</script>
</head><body></body></html>`

const searchHTML = `<!DOCTYPE html><html><head>
<script id="__NEXT_DATA__" type="application/json">
{
  "props": {
    "pageProps": {
      "titleResults": {
        "results": [
          {
            "id": "tt0111161",
            "titleText": {"text": "The Shawshank Redemption"},
            "titleType": {"text": "Movie"},
            "releaseYear": {"year": 1994}
          },
          {
            "id": "tt0068646",
            "titleText": {"text": "The Godfather"},
            "titleType": {"text": "Movie"},
            "releaseYear": {"year": 1972}
          }
        ]
      }
    }
  }
}
</script>
</head><body></body></html>`

const titleHTML = `<!DOCTYPE html><html><head>
<script type="application/ld+json">
{
  "@type": "Movie",
  "@id": "https://www.imdb.com/title/tt0111161/",
  "name": "The Shawshank Redemption",
  "description": "Two imprisoned men bond over a number of years.",
  "datePublished": "1994-10-14",
  "duration": "PT2H22M",
  "aggregateRating": {"ratingValue": 9.3, "ratingCount": 2800000},
  "genre": ["Drama"],
  "director": [{"@type": "Person", "name": "Frank Darabont"}],
  "actor": [
    {"@type": "Person", "name": "Tim Robbins"},
    {"@type": "Person", "name": "Morgan Freeman"}
  ],
  "keywords": "wrongful imprisonment,prison,hope",
  "inLanguage": "en",
  "countryOfOrigin": [{"@type": "Country", "name": "United States"}]
}
</script>
</head><body></body></html>`

// ─── chart tests ──────────────────────────────────────────────────────────────

func TestChart(t *testing.T) {
	srv := serve(t, chartHTML)
	defer srv.Close()
	c := newTestClient(srv)

	titles, err := c.Chart(context.Background(), "top", 5)
	if err != nil {
		t.Fatalf("Chart: %v", err)
	}
	if len(titles) != 2 {
		t.Fatalf("want 2 titles, got %d", len(titles))
	}
	first := titles[0]
	if first.Rank != 1 {
		t.Errorf("rank: want 1, got %d", first.Rank)
	}
	if first.ID != "tt0111161" {
		t.Errorf("id: want tt0111161, got %q", first.ID)
	}
	if first.Name != "The Shawshank Redemption" {
		t.Errorf("name: got %q", first.Name)
	}
	if first.Rating != "9.3" {
		t.Errorf("rating: want 9.3, got %q", first.Rating)
	}
	if first.Votes != "2800000" {
		t.Errorf("votes: want 2800000, got %q", first.Votes)
	}
	if first.Genre != "Drama" {
		t.Errorf("genre: want Drama, got %q", first.Genre)
	}
	if first.Type != "Movie" {
		t.Errorf("type: want Movie, got %q", first.Type)
	}

	second := titles[1]
	if second.Genre != "Crime/Drama" {
		t.Errorf("second genre: want Crime/Drama, got %q", second.Genre)
	}
}

func TestChartLimit(t *testing.T) {
	srv := serve(t, chartHTML)
	defer srv.Close()
	c := newTestClient(srv)

	titles, err := c.Chart(context.Background(), "top", 1)
	if err != nil {
		t.Fatalf("Chart: %v", err)
	}
	if len(titles) != 1 {
		t.Errorf("want 1, got %d", len(titles))
	}
}

func TestChartUnknown(t *testing.T) {
	srv := serve(t, chartHTML)
	defer srv.Close()
	c := newTestClient(srv)

	_, err := c.Chart(context.Background(), "bogus", 5)
	if err == nil {
		t.Error("want error for unknown chart")
	}
}

// ─── search tests ─────────────────────────────────────────────────────────────

func TestSearch(t *testing.T) {
	srv := serve(t, searchHTML)
	defer srv.Close()
	c := newTestClient(srv)

	titles, err := c.Search(context.Background(), "shawshank", 5)
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(titles) != 2 {
		t.Fatalf("want 2, got %d", len(titles))
	}
	first := titles[0]
	if first.ID != "tt0111161" {
		t.Errorf("id: got %q", first.ID)
	}
	if first.Name != "The Shawshank Redemption" {
		t.Errorf("name: got %q", first.Name)
	}
	if first.Year != "1994" {
		t.Errorf("year: want 1994, got %q", first.Year)
	}
	if first.Type != "Movie" {
		t.Errorf("type: got %q", first.Type)
	}
	if first.Rank != 1 {
		t.Errorf("rank: want 1, got %d", first.Rank)
	}
}

// ─── title tests ──────────────────────────────────────────────────────────────

func TestTitleByID(t *testing.T) {
	srv := serve(t, titleHTML)
	defer srv.Close()
	c := newTestClient(srv)

	td, err := c.TitleByID(context.Background(), "tt0111161")
	if err != nil {
		t.Fatalf("TitleByID: %v", err)
	}
	if td.ID != "tt0111161" {
		t.Errorf("id: got %q", td.ID)
	}
	if td.Name != "The Shawshank Redemption" {
		t.Errorf("name: got %q", td.Name)
	}
	if td.Year != "1994" {
		t.Errorf("year: want 1994, got %q", td.Year)
	}
	if td.Rating != "9.3" {
		t.Errorf("rating: got %q", td.Rating)
	}
	if td.Votes != "2800000" {
		t.Errorf("votes: got %q", td.Votes)
	}
	if td.Genre != "Drama" {
		t.Errorf("genre: got %q", td.Genre)
	}
	if td.Type != "Movie" {
		t.Errorf("type: got %q", td.Type)
	}
	if td.Duration != "PT2H22M" {
		t.Errorf("duration: got %q", td.Duration)
	}
	if td.Language != "en" {
		t.Errorf("language: got %q", td.Language)
	}
	if td.Country != "United States" {
		t.Errorf("country: got %q", td.Country)
	}
	if len(td.Directors) != 1 || td.Directors[0] != "Frank Darabont" {
		t.Errorf("directors: got %v", td.Directors)
	}
	if len(td.Actors) != 2 || td.Actors[0] != "Tim Robbins" {
		t.Errorf("actors: got %v", td.Actors)
	}
	if len(td.Keywords) != 3 {
		t.Errorf("keywords count: want 3, got %d: %v", len(td.Keywords), td.Keywords)
	}
}

func TestTitleByURL(t *testing.T) {
	srv := serve(t, titleHTML)
	defer srv.Close()
	c := newTestClient(srv)

	td, err := c.TitleByID(context.Background(), "https://www.imdb.com/title/tt0111161/")
	if err != nil {
		t.Fatalf("TitleByID (URL): %v", err)
	}
	if td.ID != "tt0111161" {
		t.Errorf("id: got %q", td.ID)
	}
}

// ─── unit tests for parse helpers ────────────────────────────────────────────

func TestExtractID(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"tt0111161", "tt0111161"},
		{"https://www.imdb.com/title/tt0111161/", "tt0111161"},
		{"https://www.imdb.com/title/tt0068646", "tt0068646"},
		{"/title/tt9999999/", "tt9999999"},
	}
	for _, tc := range cases {
		got := extractID(tc.in)
		if got != tc.want {
			t.Errorf("extractID(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestExtractJSONLD(t *testing.T) {
	html := `<html>
<script type="application/ld+json">{"@type":"BreadcrumbList","items":[]}</script>
<script type="application/ld+json">{"@type":"Movie","name":"Test"}</script>
</html>`
	m, err := extractJSONLD([]byte(html), "Movie")
	if err != nil {
		t.Fatalf("extractJSONLD: %v", err)
	}
	if m["name"] != "Test" {
		t.Errorf("name: got %v", m["name"])
	}
}

func TestExtractNextData(t *testing.T) {
	html := `<script id="__NEXT_DATA__" type="application/json">{"hello":"world"}</script>`
	m, err := extractNextData([]byte(html))
	if err != nil {
		t.Fatalf("extractNextData: %v", err)
	}
	if m["hello"] != "world" {
		t.Errorf("hello: got %v", m["hello"])
	}
}
