package morningpaper

import (
	"encoding/xml"
	"strings"
	"time"
	"unicode/utf8"
)

// Post is the record emitted for a Morning Paper blog post.
type Post struct {
	Title   string `json:"title"`
	Date    string `json:"date"`
	Summary string `json:"summary"`
	URL     string `json:"url"`
	Tags    string `json:"tags"`
}

// ─── RSS wire types ──────────────────────────────────────────────────────────

// rssRoot is the top-level RSS element.
type rssRoot struct {
	XMLName xml.Name   `xml:"rss"`
	Channel rssChannel `xml:"channel"`
}

// rssChannel holds the channel-level metadata and items.
type rssChannel struct {
	Title string    `xml:"title"`
	Items []rssItem `xml:"item"`
}

// rssItem is a single RSS item.
type rssItem struct {
	Title       string   `xml:"title"`
	Link        string   `xml:"link"`
	PubDate     string   `xml:"pubDate"`
	Description string   `xml:"description"`
	Categories  []string `xml:"category"`
}

// ─── helpers ─────────────────────────────────────────────────────────────────

// toPost converts a wire rssItem to a Post.
func toPost(it rssItem) Post {
	return Post{
		Title:   it.Title,
		Date:    parseDate(it.PubDate),
		Summary: summarize(it.Description, 200),
		URL:     it.Link,
		Tags:    strings.Join(it.Categories, ", "),
	}
}

// parseDate parses an RSS pubDate string and formats it as 2006-01-02.
// Returns the original string on parse failure.
func parseDate(s string) string {
	formats := []string{
		time.RFC1123Z,
		time.RFC1123,
		"Mon, 02 Jan 2006 15:04:05 -0700",
	}
	for _, f := range formats {
		if t, err := time.Parse(f, strings.TrimSpace(s)); err == nil {
			return t.UTC().Format("2006-01-02")
		}
	}
	return s
}

// summarize strips HTML tags, collapses whitespace, and truncates to max runes.
func summarize(s string, max int) string {
	s = stripHTML(s)
	// collapse whitespace runs
	fields := strings.Fields(s)
	s = strings.Join(fields, " ")
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	rs := []rune(s)
	return string(rs[:max-1]) + "..."
}

// stripHTML removes HTML tags and unescapes common entities. Stdlib only.
func stripHTML(s string) string {
	var b strings.Builder
	inTag := false
	for _, r := range s {
		switch {
		case r == '<':
			inTag = true
		case r == '>':
			inTag = false
		case !inTag:
			b.WriteRune(r)
		}
	}
	out := b.String()
	out = strings.ReplaceAll(out, "&amp;", "&")
	out = strings.ReplaceAll(out, "&lt;", "<")
	out = strings.ReplaceAll(out, "&gt;", ">")
	out = strings.ReplaceAll(out, "&quot;", `"`)
	out = strings.ReplaceAll(out, "&#39;", "'")
	out = strings.ReplaceAll(out, "&apos;", "'")
	out = strings.ReplaceAll(out, "&#8230;", "...")
	out = strings.ReplaceAll(out, "&#160;", " ")
	out = strings.ReplaceAll(out, "&nbsp;", " ")
	return strings.TrimSpace(out)
}
