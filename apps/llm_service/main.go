// Command llm_service provides FirmCode's multi-provider LLM abstraction with secret/PII redaction.
package main

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/kartik-270/FirmCode/engine/pkg/httpx"
)

func buildMux(svc *Service) *http.ServeMux {
	mux := httpx.NewMux("llm_service")
	mux.HandleFunc("GET /v1/llm/profiles", func(w http.ResponseWriter, _ *http.Request) {
		httpx.WriteJSON(w, http.StatusOK, svc.profiles)
	})

	mux.HandleFunc("POST /v1/llm/triage", func(w http.ResponseWriter, r *http.Request) {
		var req TriageRequest
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
			httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request payload"})
			return
		}
		res, err := svc.Evaluate(r.Context(), req)
		if err != nil {
			httpx.WriteJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
			return
		}
		httpx.WriteJSON(w, http.StatusOK, res)
	})

	mux.HandleFunc("POST /v1/findings/{id}/explain", func(w http.ResponseWriter, r *http.Request) {
		var req TriageRequest
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
			httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request payload"})
			return
		}
		req.FindingID = r.PathValue("id")
		if req.Tier == "" {
			req.Tier = "deep"
		}
		res, err := svc.Evaluate(r.Context(), req)
		if err != nil {
			httpx.WriteJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
			return
		}
		httpx.WriteJSON(w, http.StatusOK, res)
	})

	return mux
}

func main() {
	profiles := loadModelProfiles()
	providers := map[string]Provider{
		"bedrock": &BedrockProvider{Region: httpx.EnvOr("AWS_REGION", "us-east-1")},
		"byok":    &BYOKProvider{},
	}
	svc := NewService(profiles, providers)

	addr := ":" + httpx.EnvOr("LLM_SERVICE_PORT", "8083")
	if err := httpx.Serve("llm_service", addr, buildMux(svc)); err != nil {
		log.Fatal(err)
	}
}
