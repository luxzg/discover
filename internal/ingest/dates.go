package ingest

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/url"
	"strings"
	"time"

	"discover/internal/model"

	"golang.org/x/net/html"
)

func metadataFromHTML(base *url.URL, body []byte) articleMetadata {
	doc, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		return articleMetadata{Thumbnail: thumbnailFromHTML(base, body, "")}
	}
	var headDates, articleDates, structured []time.Time
	var articles []map[string]any
	articleRoots := 0
	depthExceeded := false
	var visit func(*html.Node, bool, int, int)
	visit = func(n *html.Node, inHead bool, articleDepth, depth int) {
		if depth > 128 {
			depthExceeded = true
			return
		}
		attrs := map[string]string{}
		for _, a := range n.Attr {
			if _, exists := attrs[a.Key]; !exists {
				attrs[a.Key] = a.Val
			}
		}
		if n.Type == html.ElementNode {
			switch n.Data {
			case "aside", "nav", "footer", "template":
				return
			case "head":
				inHead = true
			}
			articleScope := n.Data == "article"
			for _, typ := range strings.Fields(attrs["itemtype"]) {
				articleScope = articleScope || articleType(typ)
			}
			if articleScope {
				if articleDepth == 0 {
					articleRoots++
				}
				articleDepth++
			}
			// Nested articles are commonly comments/recommendations, not the page.
			if articleDepth > 1 {
				return
			}
			key := strings.ToLower(strings.TrimSpace(firstNonEmpty(attrs["property"], attrs["name"], attrs["itemprop"])))
			publication := n.Data == "time" && key == "datepublished"
			if n.Data == "meta" {
				switch key {
				case "article:published_time", "datepublished", "pubdate", "parsely-pub-date", "dcterms.issued":
					publication = true
				}
			}
			if publication {
				d := metadataDate(firstNonEmpty(attrs["content"], attrs["datetime"]))
				if !d.IsZero() {
					if inHead {
						headDates = append(headDates, d)
					} else if articleDepth == 1 {
						articleDates = append(articleDates, d)
					}
				}
			}
			mimeType, _, _ := strings.Cut(attrs["type"], ";")
			if n.Data == "script" && strings.EqualFold(strings.TrimSpace(mimeType), "application/ld+json") {
				var text strings.Builder
				for child := n.FirstChild; child != nil; child = child.NextSibling {
					if child.Type == html.TextNode {
						text.WriteString(child.Data)
					}
				}
				var value any
				if json.Unmarshal([]byte(text.String()), &value) == nil {
					articles = append(articles, jsonLDArticles(value, 0)...)
				}
			}
		}
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			visit(child, inHead, articleDepth, depth+1)
		}
	}
	visit(doc, false, 0, 0)
	var image string
	if !depthExceeded && len(articles) == 1 && articleRoots <= 1 {
		image = firstNonEmpty(articleImage(articles[0]["image"], 0), articleImage(articles[0]["thumbnailUrl"], 0))
	}
	result := articleMetadata{Thumbnail: thumbnailFromHTML(base, body, image)}
	if depthExceeded {
		return result
	}
	if len(headDates) > 0 {
		result.Published = unambiguousPublication(headDates)
		return result
	}
	for _, article := range articles {
		raw, _ := article["datePublished"].(string)
		if d := metadataDate(raw); !d.IsZero() {
			structured = append(structured, d)
		}
	}
	if articleRoots == 1 {
		structured = append(structured, articleDates...)
	}
	result.Published = unambiguousPublication(structured)
	return result
}

func unambiguousPublication(dates []time.Time) time.Time {
	if len(dates) == 0 {
		return time.Time{}
	}
	for _, d := range dates[1:] {
		if !dates[0].Equal(d) {
			return time.Time{}
		}
	}
	return dates[0]
}

func metadataDate(raw string) time.Time {
	return parsePublished(raw, "")
}

func articleType(typ string) bool {
	switch strings.TrimPrefix(strings.TrimPrefix(typ, "https://schema.org/"), "http://schema.org/") {
	case "Article", "NewsArticle", "BlogPosting", "TechArticle", "ReportageNewsArticle", "AnalysisNewsArticle", "OpinionNewsArticle", "ReviewNewsArticle":
		return true
	}
	return false
}

func articleImage(value any, depth int) string {
	if depth > 4 {
		return ""
	}
	switch v := value.(type) {
	case string:
		return strings.TrimSpace(v)
	case []any:
		for _, item := range v {
			if src := articleImage(item, depth+1); src != "" {
				return src
			}
		}
	case map[string]any:
		content, _ := v["contentUrl"].(string)
		src, _ := v["url"].(string)
		return firstNonEmpty(content, src)
	}
	return ""
}

func jsonLDArticles(v any, depth int) []map[string]any {
	if depth > 16 {
		return nil
	}
	var articles []map[string]any
	switch x := v.(type) {
	case []any:
		for _, item := range x {
			articles = append(articles, jsonLDArticles(item, depth+1)...)
		}
	case map[string]any:
		types := []any{x["@type"]}
		if many, ok := x["@type"].([]any); ok {
			types = many
		}
		for _, typ := range types {
			name, _ := typ.(string)
			if articleType(name) {
				return []map[string]any{x}
			}
		}
		// Do not take a related/recommended article's publication date.
		for _, key := range []string{"mainEntity", "@graph"} {
			articles = append(articles, jsonLDArticles(x[key], depth+1)...)
		}
	}
	return articles
}

func (s *Service) refreshMissingMetadata(ctx context.Context, result *model.IngestResult) error {
	failures := &PartialRunError{}
	candidates, err := s.store.ListMetadataCandidates(ctx, s.cfg.ThumbnailRefreshMinScore, s.cfg.FeedMinScore, s.cfg.ThumbnailRefreshMaxPerRun, s.cfg.DateRefreshMaxPerRun)
	if err != nil {
		failures.add(dbFailure("metadata_candidates", err))
		return failures.err()
	}
	client := *s.articleClient
	client.Transport = &metadataBatch{transport: client.Transport, limited: make(map[string]bool)}
	for _, c := range candidates {
		if ctx.Err() != nil {
			return failures.err()
		}
		m, fetchErr := fetchArticleMetadata(ctx, &client, c.URL)
		if ctx.Err() != nil {
			// Run owns cancellation reporting. Don't mark an interrupted attempt checked.
			return failures.err()
		}
		if errors.Is(fetchErr, errMetadataDeferred) {
			result.MetadataDeferred++
			continue
		}
		result.MetadataRequests++
		if fetchErr != nil {
			result.MetadataWarnings++
			code := errorCode(fetchErr)
			var remote Failure
			if errors.As(fetchErr, &remote) {
				code = remote.Code
			}
			switch code {
			case "http_403":
				result.MetadataForbidden++
			case "http_429":
				result.MetadataLimited++
			}
			if result.MetadataWarnings <= maxFailureDetails {
				log.Printf("ingest: warning stage=metadata_fetch code=%s article_id=%d", code, c.ID)
			}
		}
		imageFilled, dateFilled, writeErr := s.store.RecordMetadata(ctx, c.ID, m.Thumbnail, m.Published)
		if writeErr != nil {
			f := dbFailure("metadata_update", writeErr)
			f.ArticleID = c.ID
			failures.add(f)
			continue
		}
		if imageFilled {
			result.ImagesFilled++
		}
		if dateFilled {
			result.DatesFilled++
		}
	}
	return failures.err()
}
