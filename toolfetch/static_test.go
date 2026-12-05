package toolfetch

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// staticServer serves one fixed body for any path, as a stand-in for a
// release-asset URL in tests.
func staticServer(t *testing.T, body []byte) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/octet-stream")
		_, _ = w.Write(body)
	}))
}
