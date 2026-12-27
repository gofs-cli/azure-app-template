package server

import (
	"net/http"

	"github.com/gofs-cli/azure-app-template/internal/server/assets"
	"github.com/gofs-cli/azure-app-template/internal/server/handlers"
	"github.com/gofs-cli/azure-app-template/internal/ui/app/pages/contacts"
	"github.com/gofs-cli/azure-app-template/internal/ui/app/pages/home"
	"github.com/gofs-cli/azure-app-template/internal/ui/app/pages/notfound"
)

func (s *Server) Routes() {
	// health checks, without sign-in or any other middleware
	s.r.HandleFunc("GET /healthz", s.healthz)
	s.r.HandleFunc("GET /readyz", s.readyz)

	// file server route for assets
	assetMux := http.NewServeMux()
	assetMux.Handle("GET /{path...}", http.StripPrefix("/assets/", handlers.NewHashedAssets(assets.FS)))
	s.r.Handle("GET /assets/{path...}", s.assetsMiddlewares(assetMux))

	// handlers for normal routes with all general middleware
	routesMux := http.NewServeMux()
	routesMux.Handle("GET /{$}", home.Index())
	routesMux.Handle("GET /", notfound.Index())

	routesMux.Handle("GET /contacts", contacts.Index(s.contacts))
	routesMux.Handle("GET /contacts/results", contacts.Results(s.contacts))
	routesMux.Handle("GET /contacts/new", contacts.New())
	routesMux.Handle("POST /contacts", contacts.Create(s.contacts))
	routesMux.Handle("POST /contacts/{id}", contacts.Update(s.contacts))
	routesMux.Handle("POST /contacts/{id}/delete", contacts.Delete(s.contacts))

	s.r.Handle("/", s.routeMiddlewares(routesMux))

	s.srv.Handler = s.r
}
