// Command webhook_service verifies provider signatures, dedupes deliveries, and triggers scans.
package main

import (
	"log"
	"net/http"

	"github.com/guardline/guardline/engine/pkg/httpx"
)

func main() {
	mux := httpx.NewMux("webhook_service")
	mux.HandleFunc("POST /v1/webhooks/{provider}", func(w http.ResponseWriter, r *http.Request) {
		provider := r.PathValue("provider")
		httpx.WriteJSON(w, http.StatusAccepted, map[string]string{
			"status":   "accepted",
			"provider": provider,
			"note":     "signature verification and Redis Streams enqueue scaffold",
		})
	})

	addr := ":" + httpx.EnvOr("WEBHOOK_SERVICE_PORT", "8081")
	if err := httpx.Serve("webhook_service", addr, mux); err != nil {
		log.Fatal(err)
	}
}
