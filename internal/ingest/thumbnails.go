package ingest

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"golang.org/x/net/html"
)

func bestThumbnailURL(values ...string) string {
	for _, raw := range values {
		if thumb := normalizeThumbnailURL(raw); thumb != "" {
			return thumb
		}
	}
	return ""
}
func normalizeThumbnailURL(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" || strings.EqualFold(raw, "null") {
		return ""
	}
	if strings.HasPrefix(strings.ToLower(raw), "data:image/") {
		return raw
	}
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	if (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil {
		return ""
	}
	return u.String()
}

type articleMetadata struct {
	Thumbnail string
	Published time.Time
}

var errMetadataDeferred = errors.New("publisher rate limited this batch")

// Each sequential enrichment pass owns its own host set. Check every hop,
// including redirects, without changing the underlying public-only transport.
type metadataBatch struct {
	transport http.RoundTripper
	limited   map[string]bool
}

func (b *metadataBatch) RoundTrip(req *http.Request) (*http.Response, error) {
	host := strings.TrimSuffix(strings.ToLower(req.URL.Hostname()), ".")
	if b.limited[host] {
		return nil, errMetadataDeferred
	}
	resp, err := b.transport.RoundTrip(req)
	if err == nil && resp.StatusCode == http.StatusTooManyRequests {
		b.limited[host] = true
	}
	return resp, err
}

func fetchArticleMetadata(ctx context.Context, client *http.Client, articleURL string) (articleMetadata, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimSpace(articleURL), nil)
	if err != nil {
		return articleMetadata{}, Failure{Stage: "thumbnail_fetch", Code: "invalid_url", cause: err}
	}
	if err := validateArticleURL(req.URL); err != nil {
		return articleMetadata{}, err
	}
	req.Header.Set("User-Agent", "discover")
	req.Header.Set("Accept", "text/html,application/xhtml+xml")
	resp, err := client.Do(req)
	if err != nil {
		return articleMetadata{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return articleMetadata{}, Failure{Stage: "thumbnail_fetch", Code: fmt.Sprintf("http_%d", resp.StatusCode)}
	}
	const maxBody = 1 << 20
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBody+1))
	if err != nil {
		return articleMetadata{}, Failure{Stage: "thumbnail_fetch", Code: "response_read", cause: err}
	}
	if len(body) > maxBody {
		// An early complete image tag is useful, but a partial document cannot
		// establish that publication evidence is unambiguous.
		return articleMetadata{Thumbnail: thumbnailFromHTML(resp.Request.URL, body[:maxBody], "")}, Failure{Stage: "metadata_fetch", Code: "response_too_large"}
	}
	// Resolve against the final validated redirect target, not the starting URL.
	return metadataFromHTML(resp.Request.URL, body), nil
}

func thumbnailFromHTML(base *url.URL, body []byte, structured string) string {
	tokenizer := html.NewTokenizer(bytes.NewReader(body))
	fallback := ""
	baseSeen := false
	for {
		typ := tokenizer.Next()
		if typ == html.ErrorToken {
			return firstNonEmpty(resolveThumbnailCandidate(base, structured), fallback)
		}
		if typ != html.StartTagToken && typ != html.SelfClosingTagToken {
			continue
		}
		token := tokenizer.Token()
		if token.Data != "meta" && token.Data != "link" && token.Data != "base" {
			continue
		}
		attrs := make(map[string]string, len(token.Attr))
		for _, attr := range token.Attr {
			// HTML uses the first duplicate attribute. Token() already unescapes
			// entities once, with HTML attribute-context rules.
			if _, exists := attrs[attr.Key]; !exists {
				attrs[attr.Key] = strings.TrimSpace(attr.Val)
			}
		}
		if token.Data == "base" {
			if !baseSeen && attrs["href"] != "" {
				baseSeen = true
				if candidate, err := url.Parse(attrs["href"]); err == nil {
					if base != nil {
						candidate = base.ResolveReference(candidate)
					}
					if candidate.Scheme == "http" || candidate.Scheme == "https" {
						base = candidate
					}
				}
			}
			continue
		}
		if token.Data == "meta" {
			prop := strings.ToLower(firstNonEmpty(attrs["property"], attrs["name"]))
			if prop == "og:image" || prop == "og:image:url" || prop == "og:image:secure_url" || prop == "twitter:image" || prop == "twitter:image:src" {
				if out := resolveThumbnailCandidate(base, attrs["content"]); out != "" {
					return out
				}
			}
		} else {
			rels := strings.Fields(strings.ToLower(attrs["rel"]))
			for _, rel := range rels {
				if rel == "image_src" && attrs["href"] != "" {
					if src := resolveThumbnailCandidate(base, attrs["href"]); src != "" {
						structured = src
					}
				} else if fallback == "" && rel == "preload" && strings.EqualFold(attrs["as"], "image") {
					fallback = resolveThumbnailCandidate(base, attrs["href"])
				}
			}
		}
	}
}

func resolveThumbnailCandidate(base *url.URL, raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if strings.HasPrefix(strings.ToLower(raw), "data:image/") {
		return raw
	}
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	if base != nil {
		u = base.ResolveReference(u)
	}
	// This only records a browser image URL. It never fetches/proxies the image.
	return normalizeThumbnailURL(u.String())
}
