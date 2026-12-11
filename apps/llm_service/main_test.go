package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type stubProvider struct {
	calls      int
	lastPrompt string
	response   string
}

func (s *stubProvider) Name() string { return "bedrock" }

func (s *stubProvider) Complete(_ context.Context, req CompletionRequest) (string, error) {
	s.calls++
	s.lastPrompt = req.UserPrompt
	return s.response, nil
}

func TestScrubbingConfidenceGuardrailAndTenantIsolation(t *testing.T) {
	stub := &stubProvider{
		response: `{"verdict":"false_positive","exploitability":"none","confidence":0.40,"reasoning":"uncertain"}`,
	}
	svc := NewService(ModelProfiles{
		DefaultProvider:     "bedrock",
		FastModel:           "fast-test-model",
		ConfidenceThreshold: 0.75,
	}, map[string]Provider{"bedrock": stub})

	mux := buildMux(svc)

	body, _ := json.Marshal(TriageRequest{
		TenantID:    "ten_a",
		FindingID:   "fnd_1",
		Fingerprint: "fp_1234",
		RuleID:      "firmcode.py.sqli",
		Snippet:     `token = "ghp_1234567890abcdef1234567890abcdef1234"; q = f"SELECT {x}"`,
	})

	req := httptest.NewRequest(http.MethodPost, "/v1/llm/triage", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if strings.Contains(stub.lastPrompt, "ghp_1234567890abcdef1234567890abcdef1234") {
		t.Fatal("secret leaked into LLM prompt")
	}

	var res TriageResult
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	if res.Verdict != "needs_review" {
		t.Fatalf("expected low-confidence false_positive to downgrade to needs_review, got %q", res.Verdict)
	}
	if res.RedactionsApplied == 0 {
		t.Fatal("expected at least 1 secret redaction")
	}

	// Same tenant + fingerprint hits cache; different tenant must NOT reuse cache.
	reqCached := httptest.NewRequest(http.MethodPost, "/v1/llm/triage", bytes.NewReader(body))
	recCached := httptest.NewRecorder()
	mux.ServeHTTP(recCached, reqCached)
	if stub.calls != 1 {
		t.Fatalf("expected cached hit on same tenant, got %d provider calls", stub.calls)
	}

	otherTenantBody, _ := json.Marshal(TriageRequest{
		TenantID:    "ten_b",
		FindingID:   "fnd_1",
		Fingerprint: "fp_1234",
		RuleID:      "firmcode.py.sqli",
		Snippet:     `q = f"SELECT {x}"`,
	})
	reqOther := httptest.NewRequest(http.MethodPost, "/v1/llm/triage", bytes.NewReader(otherTenantBody))
	mux.ServeHTTP(httptest.NewRecorder(), reqOther)
	if stub.calls != 2 {
		t.Fatalf("expected cache isolation across tenants, got %d provider calls", stub.calls)
	}
}
