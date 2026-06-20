// Package mathcounts is the library behind the mathcounts command line:
// the HTTP client, request shaping, and typed data models for mathcounts.org.
//
// The client fetches HTML pages from mathcounts.org and extracts competition
// data and problem-of-the-week information. It uses og:meta tags for structured
// data and regex-based link extraction for competition archives.
package mathcounts

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"golang.org/x/net/html"
)

// DefaultUserAgent identifies the client to mathcounts.org.
const DefaultUserAgent = "mathcounts-cli/dev (+https://github.com/tamnd/mathcounts-cli)"

// Host is the mathcounts.org hostname.
const Host = "www.mathcounts.org"

// BaseURL is the root every request is built from.
const BaseURL = "https://" + Host

// archivePath is the path to past competition problems.
const archivePath = "/resources/past-competition-problems"

// potwPath is the path to the Problem of the Week.
const potwPath = "/resources/problem-of-the-week"

// reCompYear matches a 4-digit year in a URL or title.
var reCompYear = regexp.MustCompile(`\b(20\d{2}|199\d|198\d)\b`)

// reCompLevel matches a competition level keyword (case-insensitive).
var reCompLevel = regexp.MustCompile(`(?i)\b(chapter|state|national|school|team)\b`)

// validLevels is the set of accepted level names.
var validLevels = map[string]bool{
	"chapter":  true,
	"state":    true,
	"national": true,
	"school":   true,
}

// Config holds constructor parameters for the Client.
type Config struct {
	BaseURL   string
	UserAgent string
	Rate      time.Duration
	Timeout   time.Duration
	Retries   int
}

// DefaultConfig returns sensible production defaults.
func DefaultConfig() Config {
	return Config{
		BaseURL:   BaseURL,
		UserAgent: DefaultUserAgent,
		Rate:      500 * time.Millisecond,
		Timeout:   30 * time.Second,
		Retries:   3,
	}
}

// Client talks to mathcounts.org over HTTP.
type Client struct {
	cfg        Config
	httpClient *http.Client
	last       time.Time
}

// NewClient returns a Client ready to use.
func NewClient(cfg Config) *Client {
	return &Client{
		cfg:        cfg,
		httpClient: &http.Client{Timeout: cfg.Timeout},
	}
}

// List returns past competition resources, filtered by year and/or level.
func (c *Client) List(ctx context.Context, year int, level string, limit int) ([]Competition, error) {
	if level != "" {
		level = strings.ToLower(level)
		if !validLevels[level] {
			return nil, fmt.Errorf("unknown level %q; valid levels: chapter, state, national, school", level)
		}
	}

	body, err := c.get(ctx, c.cfg.BaseURL+archivePath)
	if err != nil {
		return nil, err
	}

	comps := c.parseCompetitions(body)
	var result []Competition
	rank := 0
	for _, comp := range comps {
		if year > 0 && comp.Year != year {
			continue
		}
		if level != "" && !strings.EqualFold(comp.Level, level) {
			continue
		}
		rank++
		comp.Rank = rank
		result = append(result, comp)
		if limit > 0 && len(result) >= limit {
			break
		}
	}
	return result, nil
}

// POTW fetches the Problem of the Week page and returns structured data.
func (c *Client) POTW(ctx context.Context) (*POTW, error) {
	rawURL := c.cfg.BaseURL + potwPath
	body, err := c.get(ctx, rawURL)
	if err != nil {
		return nil, err
	}
	meta := parseMeta(body)
	potw := &POTW{
		URL: rawURL,
	}
	if t, ok := meta["og:title"]; ok {
		potw.Title = t
	}
	if d, ok := meta["og:description"]; ok {
		potw.Description = d
	}
	if img, ok := meta["og:image"]; ok {
		potw.ImageURL = img
	}
	if dt, ok := meta["article:published_time"]; ok {
		potw.PublishedAt = dt
	} else if dt, ok := meta["date"]; ok {
		potw.PublishedAt = dt
	}
	if potw.Title == "" {
		potw.Title = extractTitleFromHTML(body)
	}
	return potw, nil
}

// Export returns all competitions (optionally filtered by year).
func (c *Client) Export(ctx context.Context, year int) ([]Competition, error) {
	return c.List(ctx, year, "", 0)
}

// Info returns aggregate statistics about available competitions.
func (c *Client) Info(ctx context.Context) (Info, error) {
	comps, err := c.List(ctx, 0, "", 0)
	if err != nil {
		return Info{}, err
	}
	minYear, maxYear := 9999, 0
	for _, comp := range comps {
		if comp.Year < minYear {
			minYear = comp.Year
		}
		if comp.Year > maxYear {
			maxYear = comp.Year
		}
	}
	if len(comps) == 0 {
		minYear = 0
		maxYear = 0
	}
	return Info{
		Site:      Host,
		MinYear:   minYear,
		MaxYear:   maxYear,
		TotalComp: len(comps),
	}, nil
}

// parseCompetitions extracts competition links from the archive HTML page.
func (c *Client) parseCompetitions(body []byte) []Competition {
	doc, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		return c.parseCompetitionsRegex(body)
	}

	var comps []Competition
	seen := map[string]bool{}
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "a" {
			href := ""
			for _, attr := range n.Attr {
				if attr.Key == "href" {
					href = attr.Val
					break
				}
			}
			text := strings.TrimSpace(nodeText(n))
			if href != "" && text != "" && !seen[href] {
				if comp, ok := parseCompetitionLink(href, text, c.cfg.BaseURL); ok {
					seen[href] = true
					comps = append(comps, comp)
				}
			}
		}
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(doc)
	return comps
}

// parseCompetitionsRegex is a fallback using regex.
func (c *Client) parseCompetitionsRegex(body []byte) []Competition {
	hrefRE := regexp.MustCompile(`href="([^"]+)"[^>]*>([^<]+)<`)
	var comps []Competition
	for _, m := range hrefRE.FindAllSubmatch(body, -1) {
		href := string(m[1])
		text := string(m[2])
		if comp, ok := parseCompetitionLink(href, text, c.cfg.BaseURL); ok {
			comps = append(comps, comp)
		}
	}
	return comps
}

// parseCompetitionLink tries to parse a single link into a Competition.
func parseCompetitionLink(href, text, baseURL string) (Competition, bool) {
	yearM := reCompYear.FindString(href + " " + text)
	if yearM == "" {
		return Competition{}, false
	}
	year, err := strconv.Atoi(yearM)
	if err != nil {
		return Competition{}, false
	}

	levelM := reCompLevel.FindStringSubmatch(strings.ToLower(href + " " + text))
	if len(levelM) < 2 {
		return Competition{}, false
	}
	level := strings.ToLower(levelM[1])
	if level == "team" {
		level = "national"
	}

	rawURL := href
	if strings.HasPrefix(href, "/") {
		rawURL = baseURL + href
	} else if !strings.HasPrefix(href, "http") {
		rawURL = baseURL + "/" + href
	}

	return Competition{
		Year:  year,
		Level: level,
		Title: strings.TrimSpace(text),
		URL:   rawURL,
	}, true
}

// parseMeta extracts og:* and other meta tag content from HTML.
func parseMeta(body []byte) map[string]string {
	meta := map[string]string{}
	doc, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		return parseMetaRegex(body)
	}
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "meta" {
			var name, property, content string
			for _, attr := range n.Attr {
				switch attr.Key {
				case "name":
					name = attr.Val
				case "property":
					property = attr.Val
				case "content":
					content = attr.Val
				}
			}
			key := property
			if key == "" {
				key = name
			}
			if key != "" && content != "" {
				meta[key] = content
			}
		}
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(doc)
	return meta
}

// parseMetaRegex is a fallback meta parser using regex.
func parseMetaRegex(body []byte) map[string]string {
	meta := map[string]string{}
	metaRE := regexp.MustCompile(`<meta[^>]+(?:property|name)="([^"]+)"[^>]+content="([^"]+)"`)
	for _, m := range metaRE.FindAllSubmatch(body, -1) {
		meta[string(m[1])] = string(m[2])
	}
	return meta
}

// extractTitleFromHTML gets the page <title> text.
func extractTitleFromHTML(body []byte) string {
	doc, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		return ""
	}
	var title string
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "title" {
			title = strings.TrimSpace(nodeText(n))
			return
		}
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(doc)
	return title
}

// nodeText returns the concatenated text content of an HTML node tree.
func nodeText(n *html.Node) string {
	if n.Type == html.TextNode {
		return n.Data
	}
	var sb strings.Builder
	for child := n.FirstChild; child != nil; child = child.NextSibling {
		sb.WriteString(nodeText(child))
	}
	return sb.String()
}

// get fetches a URL and returns the body bytes with pacing and retry.
func (c *Client) get(ctx context.Context, rawURL string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt <= c.cfg.Retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff(attempt)):
			}
		}
		body, retry, err := c.do(ctx, rawURL)
		if err == nil {
			return body, nil
		}
		lastErr = err
		if !retry {
			return nil, err
		}
	}
	return nil, fmt.Errorf("get %s: %w", rawURL, lastErr)
}

func (c *Client) do(ctx context.Context, rawURL string) ([]byte, bool, error) {
	c.pace()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", c.cfg.UserAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		return nil, true, fmt.Errorf("http %d", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("http %d", resp.StatusCode)
	}
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, true, err
	}
	return b, false, nil
}

// pace enforces the inter-request rate limit.
func (c *Client) pace() {
	if c.cfg.Rate <= 0 {
		return
	}
	if wait := c.cfg.Rate - time.Since(c.last); wait > 0 {
		time.Sleep(wait)
	}
	c.last = time.Now()
}

func backoff(attempt int) time.Duration {
	d := time.Duration(attempt) * 500 * time.Millisecond
	if d > 5*time.Second {
		return 5 * time.Second
	}
	return d
}
