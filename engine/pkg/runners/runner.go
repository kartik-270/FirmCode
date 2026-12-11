// Package runners defines common interfaces for embedded and subprocess security scanners.
package runners

import (
	"context"

	"github.com/kartik-270/FirmCode/engine/pkg/finding"
	"github.com/kartik-270/FirmCode/engine/pkg/planner"
)

// Tier identifies the analysis tier an engine executes within.
type Tier string

const (
	TierInstant Tier = "T0"
	TierFast    Tier = "T1"
	TierDeep    Tier = "T2"
)

// Runner executes a scanner (Gitleaks, OSV-Scanner, Opengrep, Trivy, or custom Go AST rules).
type Runner interface {
	Name() string
	Tier() Tier
	Run(ctx context.Context, workDir string, plan planner.ReviewPlan) ([]finding.Finding, error)
}
