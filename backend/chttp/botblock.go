package chttp

import "net/http"

// BlockBotsMiddleware rejects requests of scrapers that crawl dictionary
// pages with endless q × prefix combinations through residential proxy
// networks. They are recognized by their fixed browser signatures, so the
// requests are refused before reaching SSR and Elasticsearch.
func BlockBotsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if isQPrefixScraper(r) || isHeadlessChromeScraper(r) {
			http.Error(w, http.StatusText(http.StatusForbidden), http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func isQPrefixScraper(r *http.Request) bool {
	if r.UserAgent() != "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/142.0.0.0 Safari/537.36" {
		return false
	}
	if r.Header.Get("Accept-Language") != "en-US,en;q=0.9" || r.Referer() != "" {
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
