package home

import (
	"net/http"

	"github.com/gofs-cli/azure-app-template/internal/ui"
)

func Index() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ui.Render(w, "home/index", nil)
	})
}
