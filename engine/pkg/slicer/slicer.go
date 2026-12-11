// Package slicer implements pure-Go Tree-sitter call-graph and dependency-cone slicing for T2.
package slicer

import (
	"context"

	"github.com/kartik-270/FirmCode/engine/pkg/finding"
)

// CodeSlice represents a minimal, cross-file call-graph extract passed to llm_service.
type CodeSlice struct {
	FindingFingerprint string             `json:"finding_fingerprint"`
	Files              map[string]string  `json:"files"`
	CallChain          []finding.Location `json:"call_chain"`
}

// Slicer extracts multi-file caller/callee context around candidate findings.
type Slicer interface {
	Extract(ctx context.Context, workDir string, coneFiles []string, candidates []finding.Finding) ([]CodeSlice, error)
}
