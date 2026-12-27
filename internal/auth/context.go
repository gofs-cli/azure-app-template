package auth

import (
	"context"
	"net/http"

	"github.com/gofs-cli/azure-app-template/internal/config"
)

type contextKey string

var userContextKey contextKey = "user"

func UserFromContext(ctx context.Context) *User {
	if user, ok := ctx.Value(userContextKey).(*User); ok {
		return user
	}
	return nil
}

func WithUser(ctx context.Context, user *User) context.Context {
	return context.WithValue(ctx, userContextKey, user)
}

// Middleware adds the signed-in user to the request context, and answers 401
// when there is none. With ENV=local every request is made by LocalUser;
// a cloud build (-tags cloud) has no local mode.
func Middleware(env config.Environment) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user := &LocalUser
			if !env.Local() {
				user = userFromHeaders(r.Header)
			}
			if user == nil {
				http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
				return
			}
			next.ServeHTTP(w, r.WithContext(WithUser(r.Context(), user)))
		})
	}
}

// userFromHeaders reads the user that Azure's built-in authentication signed
// in, or returns nil. Azure sets these headers and does not let external
// requests set them, so they can only be trusted when built-in authentication
// is turned on and is the only way to reach the app.
func userFromHeaders(h http.Header) *User {
	id := h.Get("X-MS-CLIENT-PRINCIPAL-ID")
	if id == "" {
		return nil
	}
	return &User{ID: id, Name: h.Get("X-MS-CLIENT-PRINCIPAL-NAME")}
}
