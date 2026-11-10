package main

import (
	"mime"
	"net/http"
	"os"
	"strings"
	"time"

	"gr33n-api/internal/httputil"
)

// securityHeadersMiddleware adds baseline HTTP security headers on every response.
func securityHeadersMiddleware(next http.Handler) http.Handler {
	hsts := strings.EqualFold(strings.TrimSpace(os.Getenv("SECURITY_HSTS_ENABLED")), "true")
	cspReportOnly := strings.TrimSpace(os.Getenv("SECURITY_CSP_REPORT_ONLY"))
	if cspReportOnly == "" {
		cspReportOnly = "default-src 'self'; frame-ancestors 'none'"
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Content-Security-Policy-Report-Only", cspReportOnly)
		if hsts {
			w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		next.ServeHTTP(w, r)
	})
}

func wrapHTTPMiddleware(mux http.Handler) http.Handler {
	return corsMiddleware(securityHeadersMiddleware(requestBodyLimit(mux)))
}

func requestBodyLimit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		limit := int64(32 << 20)
		mediaType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if mediaType == "application/json" || strings.HasSuffix(mediaType, "+json") {
			limit = 2 << 20
		}
		if r.ContentLength > limit {
			httputil.WriteError(w, http.StatusRequestEntityTooLarge, "request body too large")
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, limit)
		next.ServeHTTP(w, r)
	})
}

func newHTTPServer(address string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              address,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		IdleTimeout:       90 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}
}
