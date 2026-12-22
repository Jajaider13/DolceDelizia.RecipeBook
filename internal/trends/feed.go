package trends

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"io"
	"net/url"
	"path"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

type feedEntry struct {
	Title       string
	Link        string
	Description string
	HTML        string
	Author      string
	ImageURL    string
	VideoID     string
	Published   *time.Time
	Categories  []string
}

type rssEnclosure struct {
	URL  string `xml:"url,attr"`
	Type string `xml:"type,attr"`
}

type mediaRef struct {
	URL    string `xml:"url,attr"`
	Medium string `xml:"medium,attr"`
	Type   string `xml:"type,attr"`
}

type mediaGroup struct {
	Title       string     `xml:"http://search.yahoo.com/mrss/ title"`
	Description string     `xml:"http://search.yahoo.com/mrss/ description"`
	Content     []mediaRef `xml:"http://search.yahoo.com/mrss/ content"`
	Thumbs      []mediaRef `xml:"http://search.yahoo.com/mrss/ thumbnail"`
}

type rssItem struct {
	Title        string         `xml:"title"`
	Link         string         `xml:"link"`
	GUID         string         `xml:"guid"`
	Description  string         `xml:"description"`
	Content      string         `xml:"http://purl.org/rss/1.0/modules/content/ encoded"`
	Creator      string         `xml:"http://purl.org/dc/elements/1.1/ creator"`
	DCDate       string         `xml:"http://purl.org/dc/elements/1.1/ date"`
	Author       string         `xml:"author"`
	PubDate      string         `xml:"pubDate"`
	Categories   []string       `xml:"category"`
	Enclosures   []rssEnclosure `xml:"enclosure"`
	MediaContent []mediaRef     `xml:"http://search.yahoo.com/mrss/ content"`
	MediaThumbs  []mediaRef     `xml:"http://search.yahoo.com/mrss/ thumbnail"`
	MediaGroup   mediaGroup     `xml:"http://search.yahoo.com/mrss/ group"`
}

type atomLink struct {
	Href string `xml:"href,attr"`
	Rel  string `xml:"rel,attr"`
}

type atomCategory struct {
	Term string `xml:"term,attr"`
}

type atomEntry struct {
	ID          string         `xml:"id"`
	Title       string         `xml:"title"`
	Links       []atomLink     `xml:"link"`
	Published   string         `xml:"published"`
	Updated     string         `xml:"updated"`
	AuthorName  string         `xml:"author>name"`
	Summary     string         `xml:"summary"`
	Content     string         `xml:"content"`
	VideoID     string         `xml:"http://www.youtube.com/xml/schemas/2015 videoId"`
	Categories  []atomCategory `xml:"category"`
	MediaThumbs []mediaRef     `xml:"http://search.yahoo.com/mrss/ thumbnail"`
	MediaGroup  mediaGroup     `xml:"http://search.yahoo.com/mrss/ group"`
}

var errNotFeed = errors.New("el contenido no es un feed RSS/Atom válido")

// ParseFeed interpreta RSS 2.0, RSS 1.0 (RDF) y Atom (incluye feeds de YouTube).
func ParseFeed(data []byte) (string, []feedEntry, error) {
	dec := xml.NewDecoder(bytes.NewReader(data))
	dec.Strict = false
	dec.Entity = xml.HTMLEntity
	dec.CharsetReader = charsetReader

	for {
		tok, err := dec.Token()
		if err != nil {
			if errors.Is(err, io.EOF) {
				return "", nil, errNotFeed
			}
			return "", nil, fmt.Errorf("XML inválido: %w", err)
		}
		se, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}

		switch strings.ToLower(se.Name.Local) {
		case "rss":
			var doc struct {
				Channel struct {
					Title string    `xml:"title"`
					Items []rssItem `xml:"item"`
				} `xml:"channel"`
			}
			if err := dec.DecodeElement(&doc, &se); err != nil {
				return "", nil, fmt.Errorf("leyendo RSS: %w", err)
			}
			return cleanText(doc.Channel.Title), mapRSS(doc.Channel.Items), nil
		case "rdf":
			var doc struct {
				Channel struct {
					Title string `xml:"title"`
				} `xml:"channel"`
				Items []rssItem `xml:"item"`
			}
			if err := dec.DecodeElement(&doc, &se); err != nil {
				return "", nil, fmt.Errorf("leyendo RDF: %w", err)
			}
			return cleanText(doc.Channel.Title), mapRSS(doc.Items), nil
		case "feed":
			var doc struct {
				Title   string      `xml:"title"`
				Entries []atomEntry `xml:"entry"`
			}
			if err := dec.DecodeElement(&doc, &se); err != nil {
				return "", nil, fmt.Errorf("leyendo Atom: %w", err)
			}
			return cleanText(doc.Title), mapAtom(doc.Entries), nil
		default:
			return "", nil, errNotFeed
		}
	}
}

func mapRSS(items []rssItem) []feedEntry {
	out := make([]feedEntry, 0, len(items))
	for _, it := range items {
		link := strings.TrimSpace(it.Link)
		if link == "" && strings.HasPrefix(strings.TrimSpace(it.GUID), "http") {
			link = strings.TrimSpace(it.GUID)
		}

		htmlBody := it.Content
		if strings.TrimSpace(htmlBody) == "" {
			htmlBody = it.Description
		}
		desc := it.Description
		if strings.TrimSpace(stripHTML(desc)) == "" {
			desc = it.Content
		}

		img := pickMedia(it.MediaContent)
		if img == "" {
			img = pickMedia(it.MediaGroup.Content)
		}
		if img == "" {
			img = firstThumb(it.MediaThumbs, it.MediaGroup.Thumbs)
		}
		if img == "" {
			for _, enc := range it.Enclosures {
				if enc.URL != "" && (strings.HasPrefix(enc.Type, "image/") || isImageURL(enc.URL)) {
					img = enc.URL
					break
				}
			}
		}
		if img == "" {
			img = firstImgSrc(it.Content)
		}
		if img == "" {
			img = firstImgSrc(it.Description)
		}

		out = append(out, feedEntry{
			Title:       cleanText(it.Title),
			Link:        link,
			Description: truncateRunes(stripHTMLKeepLines(desc), 1500),
			HTML:        htmlBody,
			Author:      cleanText(firstNonEmpty(it.Creator, it.Author)),
			ImageURL:    strings.TrimSpace(html.UnescapeString(img)),
			Published:   parseFeedTime(it.PubDate, it.DCDate),
			Categories:  cleanList(it.Categories),
		})
	}
	return out
}

func mapAtom(entries []atomEntry) []feedEntry {
	out := make([]feedEntry, 0, len(entries))
	for _, e := range entries {
		link := ""
		for _, l := range e.Links {
			rel := strings.ToLower(strings.TrimSpace(l.Rel))
			if rel == "" || rel == "alternate" {
				link = l.Href
				break
			}
		}
		if link == "" && len(e.Links) > 0 {
			link = e.Links[0].Href
		}

		img := firstThumb(e.MediaGroup.Thumbs, e.MediaThumbs)
		if img == "" {
			img = pickMedia(e.MediaGroup.Content)
		}
		if img == "" {
			img = firstImgSrc(e.Content)
		}
		if img == "" {
			img = firstImgSrc(e.Summary)
		}

		cats := make([]string, 0, len(e.Categories))
		for _, c := range e.Categories {
			if t := strings.TrimSpace(c.Term); t != "" {
				cats = append(cats, t)
			}
		}

		out = append(out, feedEntry{
			Title:       cleanText(firstNonEmpty(e.MediaGroup.Title, e.Title)),
			Link:        strings.TrimSpace(link),
			Description: truncateRunes(stripHTMLKeepLines(firstNonEmpty(e.MediaGroup.Description, e.Summary, e.Content)), 1500),
			HTML:        firstNonEmpty(e.Content, e.Summary),
			Author:      cleanText(e.AuthorName),
			ImageURL:    strings.TrimSpace(html.UnescapeString(img)),
			VideoID:     strings.TrimSpace(e.VideoID),
			Published:   parseFeedTime(e.Published, e.Updated),
			Categories:  cats,
		})
	}
	return out
}

func charsetReader(label string, input io.Reader) (io.Reader, error) {
	switch strings.ToLower(strings.TrimSpace(label)) {
	case "iso-8859-1", "latin1", "latin-1", "windows-1252", "cp1252", "iso-8859-15":
		raw, err := io.ReadAll(input)
		if err != nil {
			return nil, err
		}
		runes := make([]rune, 0, len(raw))
		for _, b := range raw {
			runes = append(runes, rune(b))
		}
		return strings.NewReader(string(runes)), nil
	default:
		return input, nil
	}
}

func pickMedia(refs []mediaRef) string {
	for _, m := range refs {
		if m.URL == "" {
			continue
		}
		if m.Medium == "image" || strings.HasPrefix(m.Type, "image/") ||
			(m.Medium == "" && m.Type == "" && isImageURL(m.URL)) {
			return m.URL
		}
	}
	return ""
}

func firstThumb(groups ...[]mediaRef) string {
	for _, g := range groups {
		for _, m := range g {
			if strings.TrimSpace(m.URL) != "" {
				return m.URL
			}
		}
	}
	return ""
}

func isImageURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	switch strings.ToLower(path.Ext(u.Path)) {
	case ".jpg", ".jpeg", ".png", ".webp", ".gif":
		return true
	default:
		return false
	}
}

var (
	imgSrcRe      = regexp.MustCompile(`(?is)<img[^>]+?src\s*=\s*["']([^"']+)["']`)
	scriptStyleRe = regexp.MustCompile(`(?is)<(script|style)[^>]*>.*?</(script|style)>`)
	lineBreakRe   = regexp.MustCompile(`(?i)<br\s*/?>|</p>|</li>|</div>|</h[1-6]>`)
	tagRe         = regexp.MustCompile(`(?s)<[^>]*>`)
)

func firstImgSrc(htmlBody string) string {
	m := imgSrcRe.FindStringSubmatch(htmlBody)
	if len(m) < 2 {
		return ""
	}
	return m[1]
}

func stripHTML(s string) string {
	s = scriptStyleRe.ReplaceAllString(s, " ")
	s = tagRe.ReplaceAllString(s, " ")
	return strings.Join(strings.Fields(html.UnescapeString(s)), " ")
}

func stripHTMLKeepLines(s string) string {
	s = scriptStyleRe.ReplaceAllString(s, " ")
	s = lineBreakRe.ReplaceAllString(s, "\n")
	s = tagRe.ReplaceAllString(s, " ")
	s = html.UnescapeString(s)

	lines := strings.Split(strings.ReplaceAll(s, "\r", ""), "\n")
	out := make([]string, 0, len(lines))
	blank := false
	for _, ln := range lines {
		clean := strings.Join(strings.Fields(ln), " ")
		if clean == "" {
			if !blank && len(out) > 0 {
				out = append(out, "")
			}
			blank = true
			continue
		}
		blank = false
		out = append(out, clean)
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}

func cleanText(s string) string {
	return stripHTML(s)
}

func cleanList(list []string) []string {
	out := make([]string, 0, len(list))
	for _, v := range list {
		if c := cleanText(v); c != "" {
			out = append(out, c)
		}
	}
	return out
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func truncateRunes(s string, max int) string {
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	runes := []rune(s)
	return strings.TrimSpace(string(runes[:max])) + "…"
}

var feedTimeLayouts = []string{
	time.RFC1123Z,
	time.RFC1123,
	time.RFC3339,
	time.RFC3339Nano,
	"Mon, 2 Jan 2006 15:04:05 -0700",
	"Mon, 2 Jan 2006 15:04:05 MST",
	"Mon, 02 Jan 2006 15:04:05 -0700",
	"2 Jan 2006 15:04:05 -0700",
	"2006-01-02T15:04:05-0700",
	"2006-01-02T15:04:05",
	"2006-01-02 15:04:05",
	"2006-01-02",
}

func parseFeedTime(values ...string) *time.Time {
	for _, raw := range values {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		for _, layout := range feedTimeLayouts {
			if t, err := time.Parse(layout, raw); err == nil {
				utc := t.UTC()
				if now := time.Now().UTC(); utc.After(now) {
					utc = now
				}
				return &utc
			}
		}
	}
	return nil
}

func resolveRef(base, ref string) string {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return ""
	}
	if strings.HasPrefix(ref, "//") {
		return "https:" + ref
	}
	r, err := url.Parse(ref)
	if err != nil {
		return ""
	}
	if r.IsAbs() {
		return r.String()
	}
	b, err := url.Parse(base)
	if err != nil {
		return ""
	}
	return b.ResolveReference(r).String()
}
