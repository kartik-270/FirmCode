// Package cache provides tenant-isolated, content-addressed scan finding caching.
package cache

import (
	"context"

	"github.com/guardline/guardline/engine/pkg/finding"
)

// Key uniquely identifies cached findings without cross-tenant or cross-config leakage.
type Key struct {
	TenantID       string
	ContentHash    string
	RulesetVersion string
	ConfigHash     string
}

// Store reads and writes content-addressed finding slices.
type Store interface {
	Get(ctx context.Context, key Key) ([]finding.Finding, bool, error)
	Put(ctx context.Context, key Key, findings []finding.Finding) error
}
