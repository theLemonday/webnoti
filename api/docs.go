package api

import (
	"encoding/json"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
)

func RegisterOpenAPIRoute(r chi.Router) {
	r.Get("/docs", serveScalarUI)
	r.HandleFunc("/openapi.json", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		spec, err := GetSwagger()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if err := json.NewEncoder(w).Encode(spec); err != nil {
			log.Printf("failed to encode spec: %v", err)
		}
	})
}

const ScalarHTML = `<!DOCTYPE html>
<html>
  <head>
    <title>API Documentation</title>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1" />
  </head>
  <body>
    <script id="api-reference" data-url="/openapi.json"></script>
    <script src="https://cdn.jsdelivr.net/npm/@scalar/api-reference"></script>
  </body>
</html>`

func serveScalarUI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(ScalarHTML))
}

func GetOpenAPIJSON(w http.ResponseWriter, r *http.Request) {
	// Read the spec file from your disk.
	// (In production, you might use Go 1.16+ //go:embed for this)
	spec, err := os.ReadFile("./api/openapi.json")
	if err != nil {
		http.Error(w, "Specification not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(spec)
}
