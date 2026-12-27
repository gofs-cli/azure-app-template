//go:build cloud

package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofs-cli/azure-app-template/internal/config"
)

func TestCloudIgnoresLocal(t *testing.T) {
	h := Middleware(config.Local)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("request without a user reached the handler")
	}))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
	if w.Code != http.StatusUnauthorized {
		t.Errorf("got %d, want %d", w.Code, http.StatusUnauthorized)
	}
}
