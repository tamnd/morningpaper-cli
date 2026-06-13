package morningpaper

import (
	"context"
	"encoding/xml"
	"fmt"
	"sort"
	"strings"
)

// Latest returns up to limit posts from the RSS feed, newest first.
func (c *Client) Latest(ctx context.Context, limit int) ([]Post, error) {
	items, err := c.fetchFeed(ctx)
	if err != nil {
		return nil, err
	}
	posts := make([]Post, 0, len(items))
	for _, it := range items {
		posts = append(posts, toPost(it))
	}
	if limit > 0 && limit < len(posts) {
		posts = posts[:limit]
	}
	return posts, nil
}

// Search returns posts whose title or description match query (case-insensitive).
func (c *Client) Search(ctx context.Context, query string, limit int) ([]Post, error) {
	items, err := c.fetchFeed(ctx)
	if err != nil {
		return nil, err
	}
	q := strings.ToLower(query)
	var posts []Post
	for _, it := range items {
		if strings.Contains(strings.ToLower(it.Title), q) ||
			strings.Contains(strings.ToLower(stripHTML(it.Description)), q) {
			posts = append(posts, toPost(it))
		}
		if limit > 0 && len(posts) >= limit {
			break
		}
	}
	return posts, nil
}

// FetchPost fetches a single post by URL and returns it. It fetches the page
// body and extracts the content via stdlib string parsing only.
func (c *Client) FetchPost(ctx context.Context, url string) (Post, error) {
	body, err := c.get(ctx, url)
	if err != nil {
		return Post{}, fmt.Errorf("fetch post: %w", err)
	}
	return parsePostPage(url, string(body)), nil
}

// parsePostPage extracts title and body text from a WordPress post page.
func parsePostPage(url, html string) Post {
	title := extractMeta(html, "og:title")
	if title == "" {
		title = extractTag(html, "title")
	}
	// Try to grab the article body from the entry-content div
	body := extractEntryContent(html)
	if body == "" {
		body = stripHTML(html)
	}
	body = summarize(body, 200)

	// pubDate from meta
	date := extractMeta(html, "article:published_time")
	if len(date) >= 10 {
		date = date[:10]
	}

	return Post{
		Title:   stripHTML(title),
		Date:    date,
		Summary: body,
		URL:     url,
	}
}

// extractEntryContent grabs text from the WordPress entry-content div.
func extractEntryContent(html string) string {
	marker := `class="entry-content"`
	idx := strings.Index(html, marker)
	if idx < 0 {
		return ""
	}
	// find the opening > after the marker
	start := strings.Index(html[idx:], ">")
	if start < 0 {
		return ""
	}
	content := html[idx+start+1:]
	// take up to the closing </div>
	end := strings.Index(content, "</div>")
	if end > 0 {
		content = content[:end]
	}
	return stripHTML(content)
}

// extractMeta reads a <meta property="..." content="..."> value.
func extractMeta(html, property string) string {
	needle := `property="` + property + `"`
	idx := strings.Index(html, needle)
	if idx < 0 {
		needle = `name="` + property + `"`
		idx = strings.Index(html, needle)
		if idx < 0 {
			return ""
		}
	}
	sub := html[idx:]
	ci := strings.Index(sub, `content="`)
	if ci < 0 {
		return ""
	}
	sub = sub[ci+9:]
	end := strings.Index(sub, `"`)
	if end < 0 {
		return ""
	}
	return sub[:end]
}

// extractTag returns the inner text of the first occurrence of <tag>...</tag>.
func extractTag(html, tag string) string {
	open := "<" + tag
	idx := strings.Index(html, open)
	if idx < 0 {
		return ""
	}
	// skip to end of opening tag
	end := strings.Index(html[idx:], ">")
	if end < 0 {
		return ""
	}
	content := html[idx+end+1:]
	close := "</" + tag + ">"
	ci := strings.Index(content, close)
	if ci < 0 {
		return ""
	}
	return stripHTML(content[:ci])
}

// TagCount holds a category name and how many times it appeared.
type TagCount struct {
	Tag   string `json:"tag"`
	Count int    `json:"count"`
}

// Tags returns the most common categories from the feed, sorted by count desc.
func (c *Client) Tags(ctx context.Context, limit int) ([]TagCount, error) {
	items, err := c.fetchFeed(ctx)
	if err != nil {
		return nil, err
	}
	counts := map[string]int{}
	for _, it := range items {
		for _, cat := range it.Categories {
			cat = strings.TrimSpace(cat)
			if cat != "" {
				counts[cat]++
			}
		}
	}
	tags := make([]TagCount, 0, len(counts))
	for t, n := range counts {
		tags = append(tags, TagCount{Tag: t, Count: n})
	}
	sort.Slice(tags, func(i, j int) bool {
		if tags[i].Count != tags[j].Count {
			return tags[i].Count > tags[j].Count
		}
		return tags[i].Tag < tags[j].Tag
	})
	if limit > 0 && limit < len(tags) {
		tags = tags[:limit]
	}
	return tags, nil
}

// fetchFeed fetches and parses the RSS feed.
func (c *Client) fetchFeed(ctx context.Context) ([]rssItem, error) {
	feedURL := c.baseURL + "/feed/"
	body, err := c.get(ctx, feedURL)
	if err != nil {
		return nil, fmt.Errorf("fetch feed: %w", err)
	}
	var root rssRoot
	if err := xml.Unmarshal(body, &root); err != nil {
		return nil, fmt.Errorf("parse feed: %w", err)
	}
	return root.Channel.Items, nil
}
