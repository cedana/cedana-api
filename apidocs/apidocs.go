// Package apidocs serves Cedana's REST APIs as web pages: OpenAPI made from the protos in this
// repository, shown with Scalar. Everything is embedded, so a page works with no internet.
package apidocs

import (
	"embed"
	"net/http"
	"path"
	"strings"
)

//go:generate go run ./gen

//go:embed docs.html docs.css docs.js scalar.js.gz cedana.json cloud.json
var files embed.FS

// The APIs there are pages of, by their OpenAPI file.
const (
	Cedana = "cedana.json" // what a spoke and a gateway serve
	Cloud  = "cloud.json"  // Cedana Cloud's, without what only its UI and staff call
)

// Where the page is served, in every service.
const (
	Path   = "/v1/docs"
	scalar = "/v1/scalar" // where it was before
)

// Register serves api's page at Path, and its OpenAPI at Path/openapi.json. Neither needs signing
// in: they show the shape of the API, and trying a call takes the caller's own token.
func Register(mux *http.ServeMux, api string) {
	serve := func(name, contentType string) http.HandlerFunc {
		body, err := files.ReadFile(name)
		if err != nil {
			panic(err) // embedded above
		}
		return func(w http.ResponseWriter, _ *http.Request) {
			h := w.Header()
			h.Set("Content-Type", contentType)
			h.Set("Cache-Control", "public, max-age=300")
			h.Set("X-Content-Type-Options", "nosniff")
			// Scalar can load fonts, a proxy and more from its own servers: the page may load nothing
			// but its own files, and call nothing but this service.
			h.Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; font-src data:; connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
			if path.Ext(name) == ".gz" {
				h.Set("Content-Encoding", "gzip")
			}
			_, _ = w.Write(body)
		}
	}
	mux.HandleFunc("GET "+Path, serve("docs.html", "text/html; charset=utf-8"))
	mux.HandleFunc("GET "+Path+"/docs.css", serve("docs.css", "text/css; charset=utf-8"))
	mux.HandleFunc("GET "+Path+"/docs.js", serve("docs.js", "text/javascript; charset=utf-8"))
	mux.HandleFunc("GET "+Path+"/scalar.js", serve("scalar.js.gz", "text/javascript; charset=utf-8"))
	mux.HandleFunc("GET "+Path+"/openapi.json", serve(api, "application/json"))
	// A relative redirect, right behind a proxy that serves the API under a prefix too.
	mux.HandleFunc("GET "+scalar, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Location", strings.TrimPrefix(Path, "/v1/"))
		w.WriteHeader(http.StatusFound)
	})
}
