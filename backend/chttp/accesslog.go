package chttp

import (
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5/middleware"
)

// AccessLogMiddleware opens the access log file at path and returns a
// middleware that writes one JSON line per request to it. The file is opened
// in append mode, so it can be rotated with logrotate's copytruncate.
func AccessLogMiddleware(path string) (func(http.Handler) http.Handler, io.Closer, error) {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil, nil, fmt.Errorf("open access log %s: %w", path, err)
	}
	logger := slog.New(slog.NewJSONHandler(f, &slog.HandlerOptions{
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if a.Key == slog.LevelKey || a.Key == slog.MessageKey {
				return slog.Attr{}
			}
			return a
		},
	}))

	mw := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)

			defer func() {
				ip, _, err := net.SplitHostPort(r.RemoteAddr)
				if err != nil {
					ip = r.RemoteAddr
				}
				status := ww.Status()
				if status == 0 {
					status = http.StatusOK
				}
				logger.Info("",
					"ip", ip,
					"method", r.Method,
					"host", r.Host,
					"uri", r.RequestURI,
					"proto", r.Proto,
					"status", status,
					"bytes", ww.BytesWritten(),
					"dur_ms", time.Since(start).Milliseconds(),
					"ua", r.UserAgent(),
					"referer", r.Referer(),
					"lang", r.Header.Get("Accept-Language"),
					"ja4", JA4(r),
				)
			}()

			next.ServeHTTP(ww, r)
		})
	}

	return mw, f, nil
}
