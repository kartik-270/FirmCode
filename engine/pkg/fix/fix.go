// Package fix defines deterministic codemods, patch generation, and sandbox verification.
package fix

import (
	"context"

	"github.com/guardline/guardline/engine/pkg/finding"
)

// VerificationConfidence expresses how thoroughly a generated patch was validated.
type VerificationConfidence string

const (
	ConfidenceVerified   VerificationConfidence = "verified"
	ConfidencePartial    VerificationConfidence = "partial"
	ConfidenceUnverified VerificationConfidence = "unverified"
)

// Patch represents a proposed remediation diff and its verification state.
type Patch struct {
	FindingID  string                 `json:"finding_id"`
	Type       string                 `json:"type"`
	Unified    string                 `json:"unified_diff"`
	Confidence VerificationConfidence `json:"confidence"`
}

// Verifier validates patches inside the two-stage no-egress sandbox.
type Verifier interface {
	Verify(ctx context.Context, workDir string, target finding.Finding, patch Patch) (Patch, error)
}
