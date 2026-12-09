// Package main provides Guardline's multi-provider LLM abstraction with secret/PII redaction.
package main

import (
	"context"
	"log"
	"net/http"

	"github.com/guardline/guardline/engine/pkg/httpx"
)

// ModelProfiles holds active Bedrock or BYOK model IDs resolved from .env.
type ModelProfiles struct {
	DefaultProvider string `json:"default_provider"`
	FastModel       string `json:"fast_model"`
	DeepModel       string `json:"deep_model"`
	PatchModel      string `json:"patch_model"`
}

// Provider defines the uniform LLM backend interface (Amazon Bedrock, BYOK).
type Provider interface {
	Name() string
	Complete(ctx context.Context, modelID string, systemPrompt string, redactedUserPrompt string) (string, error)
}

func loadModelProfiles() ModelProfiles {
	return ModelProfiles{
		DefaultProvider: httpx.EnvOr("LLM_DEFAULT_PROVIDER", "bedrock"),
		FastModel:       httpx.EnvOr("LLM_FAST_MODEL", ""),
		DeepModel:       httpx.EnvOr("LLM_DEEP_MODEL", ""),
		PatchModel:      httpx.EnvOr("LLM_PATCH_MODEL", ""),
	}
}

func main() {
	profiles := loadModelProfiles()
	mux := httpx.NewMux("llm_service")
	mux.HandleFunc("GET /v1/llm/profiles", func(w http.ResponseWriter, _ *http.Request) {
		httpx.WriteJSON(w, http.StatusOK, profiles)
	})
	mux.HandleFunc("POST /v1/findings/{id}/explain", func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJSON(w, http.StatusNotImplemented, map[string]string{
			"status":     "not_implemented",
			"finding_id": r.PathValue("id"),
		})
	})

	addr := ":" + httpx.EnvOr("LLM_SERVICE_PORT", "8083")
	if err := httpx.Serve("llm_service", addr, mux); err != nil {
		log.Fatal(err)
	}
}
