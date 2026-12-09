// Package github implements providers.ProviderAdapter for GitHub Apps (v1).
package github

import (
	"context"
	"errors"
	"net/http"

	"github.com/guardline/guardline/providers"
)

var errNotImplemented = errors.New("github adapter method not implemented yet")

// Adapter implements providers.ProviderAdapter using GitHub App KMS-signed JWTs.
type Adapter struct {
	AppID string
}

func (a *Adapter) Authenticate(_ context.Context, _ string, _ string, _ []string) (providers.ScopedToken, error) {
	return providers.ScopedToken{}, errNotImplemented
}

func (a *Adapter) FetchDiff(_ context.Context, _ providers.ScopedToken, _, _, _ string) (providers.Diff, error) {
	return providers.Diff{}, errNotImplemented
}

func (a *Adapter) FetchTree(_ context.Context, _ providers.ScopedToken, _, _ string, _ []string, _ string) error {
	return errNotImplemented
}

func (a *Adapter) PublishCheck(_ context.Context, _ providers.ScopedToken, _ string, _ int, _ any) error {
	return errNotImplemented
}

func (a *Adapter) SuggestChange(_ context.Context, _ providers.ScopedToken, _ string, _ int, _ string, _ int, _ string) error {
	return errNotImplemented
}

func (a *Adapter) OpenFixPR(_ context.Context, _ providers.ScopedToken, _, _, _, _, _ string) (string, error) {
	return "", errNotImplemented
}

func (a *Adapter) ParseWebhook(_ *http.Request) (providers.NormalizedEvent, error) {
	return providers.NormalizedEvent{}, errNotImplemented
}
