package main

import (
	"net/http/httptest"
	"testing"
)

func TestRoutes(t *testing.T) {
	handler := newHandler()
	for _, tc := range []struct {
		method, path string
		status       int
		body, mime   string
	}{
		{"GET", "/", 200, "<h1>Hello AppRun Shared</h1>", "text/html; charset=utf-8"},
		{"GET", "/healthz", 200, "ok\n", "text/plain; charset=utf-8"},
		{"HEAD", "/healthz", 200, "", ""},
		{"GET", "/missing", 404, "", ""},
		{"GET", "/healthz/extra", 404, "", ""},
		{"POST", "/", 405, "", ""},
		{"POST", "/healthz", 405, "", ""},
	} {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(tc.method, tc.path, nil))
			if rec.Code != tc.status {
				t.Fatalf("status = %d, want %d", rec.Code, tc.status)
			}
			if tc.mime != "" && rec.Header().Get("Content-Type") != tc.mime {
				t.Errorf("Content-Type = %q, want %q", rec.Header().Get("Content-Type"), tc.mime)
			}
			if tc.body != "" && rec.Body.String() != tc.body {
				t.Errorf("body = %q, want %q", rec.Body.String(), tc.body)
			}
		})
	}
}
