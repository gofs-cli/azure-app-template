//go:build !cloud

package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofs-cli/azure-app-template/internal/config"
)

func TestLocalUser(t *testing.T) {
	var user *User
	h := Middleware(config.Local)(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		user = UserFromContext(r.Context())
	}))
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))
	if user == nil || *user != LocalUser {
		t.Errorf("got %+v, want %+v", user, LocalUser)
	}
}
