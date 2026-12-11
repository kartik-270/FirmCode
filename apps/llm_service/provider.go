package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/kartik-270/FirmCode/engine/pkg/httpx"
)

// ModelProfiles holds active Bedrock or BYOK model IDs resolved from .env.
type ModelProfiles struct {
	DefaultProvider     string  `json:"default_provider"`
	FastModel           string  `json:"fast_model"`
	DeepModel           string  `json:"deep_model"`
	PatchModel          string  `json:"patch_model"`
	BYOKEnabled         bool    `json:"byok_enabled"`
	ConfidenceThreshold float64 `json:"confidence_threshold"`
}

// CompletionRequest holds provider-agnostic LLM invocation inputs.
type CompletionRequest struct {
	ModelID      string
	SystemPrompt string
	UserPrompt   string
	BYOKEndpoint string
	BYOKAPIKey   string
}

// Provider defines the uniform LLM backend interface (Amazon Bedrock, BYOK).
type Provider interface {
	Name() string
	Complete(ctx context.Context, req CompletionRequest) (string, error)
}

func loadModelProfiles() ModelProfiles {
	thresh := 0.75
	if raw := os.Getenv("LLM_CONFIDENCE_THRESHOLD"); raw != "" {
		if parsed, err := strconv.ParseFloat(raw, 64); err == nil && parsed > 0 && parsed <= 1 {
			thresh = parsed
		}
	}
	return ModelProfiles{
		DefaultProvider:     httpx.EnvOr("LLM_DEFAULT_PROVIDER", "bedrock"),
		FastModel:           httpx.EnvOr("LLM_FAST_MODEL", ""),
		DeepModel:           httpx.EnvOr("LLM_DEEP_MODEL", ""),
		PatchModel:          httpx.EnvOr("LLM_PATCH_MODEL", ""),
		BYOKEnabled:         httpx.EnvOr("LLM_BYOK_ENABLED", "true") == "true",
		ConfidenceThreshold: thresh,
	}
}

func (p ModelProfiles) modelForTier(tier string) string {
	switch tier {
	case "deep", "T2", "T3b":
		return p.DeepModel
	case "patch":
		return p.PatchModel
	default:
		return p.FastModel
	}
}

// BedrockProvider invokes Amazon Bedrock models configured via .env profiles.
type BedrockProvider struct {
	Region string
}

func (b *BedrockProvider) Name() string { return "bedrock" }

func (b *BedrockProvider) Complete(_ context.Context, req CompletionRequest) (string, error) {
	if req.ModelID == "" {
		return "", errors.New("bedrock model ID is empty; configure LLM_FAST_MODEL / LLM_DEEP_MODEL in .env")
	}
	return "", fmt.Errorf("aws-sdk-go-v2 bedrockruntime client not wired yet for region %s model %s", b.Region, req.ModelID)
}

// BYOKProvider calls a user-supplied OpenAI-compatible HTTPS endpoint.
type BYOKProvider struct {
	Client *http.Client
}

func (p *BYOKProvider) Name() string { return "byok" }

func (p *BYOKProvider) Complete(ctx context.Context, req CompletionRequest) (string, error) {
	if req.BYOKEndpoint == "" || req.BYOKAPIKey == "" {
		return "", errors.New("byok endpoint and api_key are required")
	}
	client := p.Client
	if client == nil {
		client = &http.Client{Timeout: 20 * time.Second}
	}

	payload := map[string]any{
		"model": req.ModelID,
		"messages": []map[string]string{
			{"role": "system", "content": req.SystemPrompt},
			{"role": "user", "content": req.UserPrompt},
		},
		"temperature": 0.0,
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, req.BYOKEndpoint, bytes.NewReader(raw))
	if err != nil {
		return "", err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+req.BYOKAPIKey)

	resp, err := client.Do(httpReq)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", err
	}
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("byok provider returned status %d", resp.StatusCode)
	}

	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return "", err
	}
	if len(parsed.Choices) == 0 {
		return "", errors.New("byok provider returned zero choices")
	}
	return parsed.Choices[0].Message.Content, nil
}
