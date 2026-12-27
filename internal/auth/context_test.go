package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofs-cli/azure-app-template/internal/config"
)

func TestMiddleware(t *testing.T) {
	azure := map[string]string{
		"X-MS-CLIENT-PRINCIPAL-ID":   "123",
		"X-MS-CLIENT-PRINCIPAL-NAME": "ada@example.test",
	}
	tests := []struct {
		name    string
		env     config.Environment
		headers map[string]string
		status  int
		user    User
	}{
		{"signed in", config.Prod, azure, http.StatusOK, User{ID: "123", Name: "ada@example.test"}},
		{"not signed in", config.Prod, nil, http.StatusUnauthorized, User{}},
		{"name without id", config.Prod, map[string]string{"X-MS-CLIENT-PRINCIPAL-NAME": "ada@example.test"}, http.StatusUnauthorized, User{}},
		{"dev is not local", config.Dev, nil, http.StatusUnauthorized, User{}},
		{"unknown environment", "", nil, http.StatusUnauthorized, User{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var user User
			h := Middleware(tt.env)(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				user = *UserFromContext(r.Context())
			}))
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			for k, v := range tt.headers {
				r.Header.Set(k, v)
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != tt.status || user != tt.user {
				t.Errorf("got %d %+v, want %d %+v", w.Code, user, tt.status, tt.user)
			}
		})
	}
}
