package chttp

import (
	"net/http"
	"strconv"
	"strings"
)

// MaxSearchPage is the deepest page of full-text search results served.
// People rarely go past the first few pages, while scrapers walk result
// pages deep, and every deep page costs a ranked, highlighted Elasticsearch
// query plus a server-side render.
const MaxSearchPage = 20

// BlockBotsMiddleware rejects requests of scrapers that crawl dictionary
// pages with endless q × prefix combinations through residential proxy
// networks. The requests are refused before reaching SSR and Elasticsearch.
func BlockBotsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if isQPrefixPage(r) || isHeadlessChromeScraper(r) {
			http.Error(w, http.StatusText(http.StatusForbidden), http.StatusForbidden)
			return
		}
		if isOutOfRangeSearchPage(r) {
			http.Error(w, http.StatusText(http.StatusNotFound), http.StatusNotFound)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// isQPrefixPage matches full page loads of a dictionary filtered by both a
// search query and a letter prefix. The scrapers keep changing their user
// agents, referers and languages, so the page itself is refused. People get
// there by navigating within the app, which loads the data through /api/.
func isQPrefixPage(r *http.Request) bool {
	if strings.HasPrefix(r.URL.Path, "/api/") {
		return false
	}
	q := r.URL.Query()
	return q.Has("q") && q.Has("prefix")
}

// isHeadlessChromeScraper matches a real (headless) Chrome fleet that loads
// q × prefix pages with all their statics. It sends a referer and a genuine
// Chrome TLS fingerprint, so it is blocked by its user agent and language
// altogether.
func isHeadlessChromeScraper(r *http.Request) bool {
	return r.UserAgent() == "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/159.0.0.0 Safari/537.36" &&
		r.Header.Get("Accept-Language") == "en-US,en;q=0.9"
}

// isOutOfRangeSearchPage matches search requests, page loads and /api/search
// alike, for a results page past MaxSearchPage or below 1. Listings without
// a query (a dictionary browsed in SortKey order) are not limited.
func isOutOfRangeSearchPage(r *http.Request) bool {
	q := r.URL.Query()
	if strings.TrimSpace(q.Get("q")) == "" || !q.Has("page") {
		return false
	}
	page, err := strconv.ParseInt(q.Get("page"), 10, 64)
	if err != nil {
		// Only digits, yet unparsable: an overflow, far past the limit.
		// Anything else the handlers read as the first page.
		return len(q.Get("page")) > 0 && strings.Trim(q.Get("page"), "0123456789") == ""
	}
	return page < 1 || page > MaxSearchPage
}
