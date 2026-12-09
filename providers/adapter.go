// Package providers defines the VCS-agnostic ProviderAdapter interface.
package providers

import (
	"context"
	"net/http"
	"time"
)

// ScopedToken holds a short-lived installation token kept only in memory.
type ScopedToken struct {
	Token     string
	ExpiresAt time.Time
}

// Diff represents changed files and patch hunks for a review range.
type Diff struct {
	BaseSHA      string
	HeadSHA      string
	ChangedFiles []string
}

// NormalizedEvent abstracts provider webhook payloads for downstream orchestrators.
type NormalizedEvent struct {
	DeliveryID     string
	Provider       string
	EventType      string
	InstallationID string
	RepoFullName   string
	PRNumber       int
	BaseSHA        string
	HeadSHA        string
	Actor          string
	AuthorRole     string
}

// ProviderAdapter connects Guardline to GitHub, GitLab, or Bitbucket.
type ProviderAdapter interface {
	Authenticate(ctx context.Context, installationID string, repoFullName string, permissions []string) (ScopedToken, error)
	FetchDiff(ctx context.Context, tok ScopedToken, repoFullName, baseSHA, headSHA string) (Diff, error)
	FetchTree(ctx context.Context, tok ScopedToken, repoFullName, sha string, paths []string, destDir string) error
	PublishCheck(ctx context.Context, tok ScopedToken, repoFullName string, prNumber int, report any) error
	SuggestChange(ctx context.Context, tok ScopedToken, repoFullName string, prNumber int, path string, line int, patch string) error
	OpenFixPR(ctx context.Context, tok ScopedToken, repoFullName, baseBranch, fixBranch, title, body string) (string, error)
	ParseWebhook(r *http.Request) (NormalizedEvent, error)
}
