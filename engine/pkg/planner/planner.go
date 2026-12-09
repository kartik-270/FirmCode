// Package planner computes AST-aware diff scopes, dependency cones, and rule selections.
package planner

import (
	"context"

	"github.com/guardline/guardline/engine/pkg/policy"
)

// ReviewPlan describes the exact files and rules a review run should execute.
type ReviewPlan struct {
	ChangedFiles   []string `json:"changed_files"`
	DependencyCone []string `json:"dependency_cone"`
	Languages      []string `json:"languages"`
	RuleSelectors  []string `json:"rule_selectors"`
}

// Planner constructs a scoped ReviewPlan for a change set and policy.
type Planner interface {
	Plan(ctx context.Context, rootDir string, changedFiles []string, pol policy.Policy) (ReviewPlan, error)
}
