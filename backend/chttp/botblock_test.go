package chttp

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestIsQPrefixScraper(t *testing.T) {
	const botUA = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/142.0.0.0 Safari/537.36"

	tests := []struct {
		name    string
		url     string
		ua      string
		lang    string
		referer string
		want    bool
	}{
		{"bot", "/tsblm2022?q=x&prefix=abc", botUA, "en-US,en;q=0.9", "", true},
		{"bot, prefix first", "/hsbm?prefix=abc&q=x", botUA, "en-US,en;q=0.9", "", true},
		{"no prefix", "/tsblm2022?q=x", botUA, "en-US,en;q=0.9", "", false},
		{"no q", "/tsblm2022?prefix=abc", botUA, "en-US,en;q=0.9", "", false},
		{"article", "/tsblm2022/x", botUA, "en-US,en;q=0.9", "", false},
		{"other UA", "/tsblm2022?q=x&prefix=abc", "Mozilla/5.0 Chrome/159.0.0.0", "en-US,en;q=0.9", "", false},
		{"other lang", "/tsblm2022?q=x&prefix=abc", botUA, "be,ru;q=0.9", "", false},
		{"with referer", "/tsblm2022?q=x&prefix=abc", botUA, "en-US,en;q=0.9", "https://verbum.by/tsblm2022?q=x", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, tt.url, nil)
			r.Header.Set("User-Agent", tt.ua)
			r.Header.Set("Accept-Language", tt.lang)
			if tt.referer != "" {
				r.Header.Set("Referer", tt.referer)
			}
			if got := isQPrefixScraper(r); got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsHeadlessChromeScraper(t *testing.T) {
	const botUA = "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/159.0.0.0 Safari/537.36"

	tests := []struct {
		name string
		url  string
		ua   string
		lang string
		want bool
	}{
		{"q × prefix page", "/tsblm2022?q=x&prefix=abc", botUA, "en-US,en;q=0.9", true},
		{"statics", "/statics/favicon.png?v1", botUA, "en-US,en;q=0.9", true},
		{"other lang", "/tsblm2022?q=x&prefix=abc", botUA, "be,ru;q=0.9", false},
		{"other version", "/tsblm2022?q=x&prefix=abc", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36", "en-US,en;q=0.9", false},
		{"other OS", "/tsblm2022?q=x&prefix=abc", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/159.0.0.0 Safari/537.36", "en-US,en;q=0.9", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, tt.url, nil)
			r.Header.Set("User-Agent", tt.ua)
			r.Header.Set("Accept-Language", tt.lang)
			r.Header.Set("Referer", "https://verbum.by/tsblm2022")
			if got := isHeadlessChromeScraper(r); got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
