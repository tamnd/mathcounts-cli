package mathcounts_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tamnd/mathcounts-cli/mathcounts"
)

const archiveHTML = `<!DOCTYPE html>
<html>
<head><title>MATHCOUNTS - Past Competitions</title></head>
<body>
<h1>Past Competition Problems</h1>
<ul>
<li><a href="/resources/past-competition-problems/2023-chapter-competition">2023 Chapter Competition</a></li>
<li><a href="/resources/past-competition-problems/2023-state-competition">2023 State Competition</a></li>
<li><a href="/resources/past-competition-problems/2023-national-competition">2023 National Competition</a></li>
<li><a href="/resources/past-competition-problems/2022-chapter-competition">2022 Chapter Competition</a></li>
<li><a href="/resources/past-competition-problems/2022-state-competition">2022 State Competition</a></li>
</ul>
</body>
</html>`

const potwHTML = `<!DOCTYPE html>
<html>
<head>
<title>MATHCOUNTS - Problem of the Week</title>
<meta property="og:title" content="Problem of the Week - Summer 2024"/>
<meta property="og:description" content="This week's challenge involves a tricky combinatorics problem."/>
<meta property="og:image" content="https://www.mathcounts.org/img/potw.jpg"/>
</head>
<body>
<h1>Problem of the Week</h1>
</body>
</html>`

func newTestClient(ts *httptest.Server) *mathcounts.Client {
	cfg := mathcounts.DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.Rate = 0
	return mathcounts.NewClient(cfg)
}

func TestListAll(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(archiveHTML))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	items, err := c.List(context.Background(), 0, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 5 {
		t.Errorf("got %d items, want 5; items: %+v", len(items), items)
	}
}

func TestListFilterByYear(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(archiveHTML))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	items, err := c.List(context.Background(), 2023, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 3 {
		t.Errorf("got %d items, want 3 for year 2023", len(items))
	}
	for _, item := range items {
		if item.Year != 2023 {
			t.Errorf("got year %d, want 2023", item.Year)
		}
	}
}

func TestListFilterByLevel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(archiveHTML))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	items, err := c.List(context.Background(), 0, "state", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Errorf("got %d items, want 2 state competitions", len(items))
	}
	for _, item := range items {
		if !strings.EqualFold(item.Level, "state") {
			t.Errorf("got level %q, want state", item.Level)
		}
	}
}

func TestListUnknownLevel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c := newTestClient(srv)
	_, err := c.List(context.Background(), 0, "regional", 0)
	if err == nil {
		t.Fatal("expected error for unknown level")
	}
}

func TestListLimit(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(archiveHTML))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	items, err := c.List(context.Background(), 0, "", 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Errorf("got %d items, want 2 (limit)", len(items))
	}
}

func TestPOTW(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(potwHTML))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	potw, err := c.POTW(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if potw.Title == "" {
		t.Error("Title should not be empty")
	}
	if !strings.Contains(potw.Title, "Problem of the Week") {
		t.Errorf("Title = %q, should contain 'Problem of the Week'", potw.Title)
	}
	if potw.Description == "" {
		t.Error("Description should not be empty")
	}
	if potw.ImageURL == "" {
		t.Error("ImageURL should not be empty")
	}
}

func TestInfo(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(archiveHTML))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	info, err := c.Info(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if info.Site == "" {
		t.Error("Site should not be empty")
	}
	if info.TotalComp != 5 {
		t.Errorf("TotalComp = %d, want 5", info.TotalComp)
	}
	if info.MinYear != 2022 {
		t.Errorf("MinYear = %d, want 2022", info.MinYear)
	}
	if info.MaxYear != 2023 {
		t.Errorf("MaxYear = %d, want 2023", info.MaxYear)
	}
}

func TestListSendsUserAgent(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Error("request carried no User-Agent")
		}
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(archiveHTML))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	_, err := c.List(context.Background(), 0, "", 0)
	if err != nil {
		t.Fatal(err)
	}
}

func TestListRetriesOn503(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(archiveHTML))
	}))
	defer srv.Close()

	cfg := mathcounts.DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0
	cfg.Retries = 3
	c := mathcounts.NewClient(cfg)

	items, err := c.List(context.Background(), 0, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) == 0 {
		t.Error("expected items after retry")
	}
}
