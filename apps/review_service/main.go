// Command review_service orchestrates scan planning, baseline diffing, findings, and check runs.
package main

import (
	"log"
	"net/http"

	"github.com/kartik-270/FirmCode/engine/pkg/httpx"
)

func main() {
	mux := httpx.NewMux("review_service")
	mux.HandleFunc("POST /v1/scans", notImplemented("trigger scan"))
	mux.HandleFunc("GET /v1/scans/{id}", notImplemented("get scan status"))
	mux.HandleFunc("GET /v1/scans/{id}/events", notImplemented("stream scan events"))
	mux.HandleFunc("GET /v1/repos/{id}/findings", notImplemented("list findings"))
	mux.HandleFunc("POST /v1/findings/{id}/triage", notImplemented("triage finding"))
	mux.HandleFunc("POST /v1/findings/{id}/fix", notImplemented("generate and verify fix"))
	mux.HandleFunc("GET /v1/rules/manifest", notImplemented("signed rule manifest"))

	addr := ":" + httpx.EnvOr("REVIEW_SERVICE_PORT", "8082")
	if err := httpx.Serve("review_service", addr, mux); err != nil {
		log.Fatal(err)
	}
}

func notImplemented(action string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		httpx.WriteJSON(w, http.StatusNotImplemented, map[string]string{
			"status": "not_implemented",
			"action": action,
		})
	}
}
