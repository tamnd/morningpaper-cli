package morningpaper_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/tamnd/morningpaper-cli/morningpaper"
)

func newTestClient(ts *httptest.Server) *morningpaper.Client {
	cfg := morningpaper.DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.Rate = 0
	return morningpaper.NewClient(cfg)
}

func TestGetSendsUserAgent(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Error("request carried no User-Agent")
		}
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	// Use feed endpoint since that's how Latest works
	srv2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Error("request carried no User-Agent")
		}
		_, _ = w.Write([]byte(sampleFeed))
	}))
	defer srv2.Close()

	c2 := newTestClient(srv2)
	posts, err := c2.Latest(context.Background(), 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(posts) == 0 {
		t.Error("expected posts, got none")
	}
	_ = c
}

func TestGetRetriesOn503(t *testing.T) {
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte(sampleFeed))
	}))
	defer srv.Close()

	cfg := morningpaper.DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0
	cfg.Retries = 5
	c := morningpaper.NewClient(cfg)

	start := time.Now()
	_, err := c.Latest(context.Background(), 5)
	if err != nil {
		t.Fatal(err)
	}
	if hits != 3 {
		t.Errorf("server saw %d hits, want 3", hits)
	}
	if time.Since(start) < 500*time.Millisecond {
		t.Error("retries did not back off")
	}
}

func TestLatest(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(sampleFeed))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	posts, err := c.Latest(context.Background(), 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(posts) != 3 {
		t.Errorf("got %d posts, want 3", len(posts))
	}
	if posts[0].Title != "Distributed consensus revisited" {
		t.Errorf("first title = %q", posts[0].Title)
	}
	if posts[0].Date != "2020-05-11" {
		t.Errorf("first date = %q, want 2020-05-11", posts[0].Date)
	}
	if posts[0].URL != "https://blog.acolyer.org/2020/05/11/distributed-consensus-revisited/" {
		t.Errorf("first URL = %q", posts[0].URL)
	}
}

func TestLatestLimit(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(sampleFeed))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	posts, err := c.Latest(context.Background(), 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(posts) != 2 {
		t.Errorf("got %d posts, want 2", len(posts))
	}
}

func TestSearch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(sampleFeed))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	posts, err := c.Search(context.Background(), "consensus", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(posts) == 0 {
		t.Error("expected at least one consensus post")
	}
	for _, p := range posts {
		if !strings.Contains(strings.ToLower(p.Title), "consensus") &&
			!strings.Contains(strings.ToLower(p.Summary), "consensus") {
			t.Errorf("post %q does not match query 'consensus'", p.Title)
		}
	}
}

func TestSearchEmpty(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(sampleFeed))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	posts, err := c.Search(context.Background(), "xyzzy_nonexistent", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(posts) != 0 {
		t.Errorf("expected 0 posts for nonexistent query, got %d", len(posts))
	}
}

func TestTags(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(sampleFeed))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	tags, err := c.Tags(context.Background(), 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(tags) == 0 {
		t.Error("expected at least one tag")
	}
	// Verify sorted by count desc
	for i := 1; i < len(tags); i++ {
		if tags[i].Count > tags[i-1].Count {
			t.Errorf("tags not sorted by count desc: %v > %v", tags[i].Count, tags[i-1].Count)
		}
	}
}

func TestSummarize(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(sampleFeed))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	posts, err := c.Latest(context.Background(), 10)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range posts {
		if len([]rune(p.Summary)) > 200 {
			t.Errorf("summary too long: %d runes in %q", len([]rune(p.Summary)), p.Title)
		}
	}
}

// sampleFeed is a minimal RSS 2.0 feed for testing.
const sampleFeed = `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0">
<channel>
<title>the morning paper</title>
<link>https://blog.acolyer.org</link>
<description>a random walk through Computer Science research, by Adrian Colyer</description>
<item>
  <title>Distributed consensus revisited</title>
  <link>https://blog.acolyer.org/2020/05/11/distributed-consensus-revisited/</link>
  <pubDate>Mon, 11 May 2020 14:00:00 +0000</pubDate>
  <category><![CDATA[Distributed systems]]></category>
  <category><![CDATA[Algorithms and data structures]]></category>
  <description><![CDATA[This paper revisits the foundations of distributed consensus and provides new insights into agreement protocols. It covers Paxos and Raft in depth.]]></description>
</item>
<item>
  <title>An overview of neural architecture search</title>
  <link>https://blog.acolyer.org/2020/03/09/neural-architecture-search/</link>
  <pubDate>Mon, 09 Mar 2020 14:00:00 +0000</pubDate>
  <category><![CDATA[Machine learning]]></category>
  <description><![CDATA[Neural architecture search automates the design of neural network topologies. This survey covers reinforcement learning, evolutionary, and gradient-based methods.]]></description>
</item>
<item>
  <title>Exploiting commutativity for practical fast replication</title>
  <link>https://blog.acolyer.org/2020/02/17/exploiting-commutativity/</link>
  <pubDate>Mon, 17 Feb 2020 14:00:00 +0000</pubDate>
  <category><![CDATA[Distributed systems]]></category>
  <description><![CDATA[This paper shows how exploiting operation commutativity can dramatically speed up replication in distributed systems.]]></description>
</item>
</channel>
</rss>`
