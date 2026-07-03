package replicate

import (
	"context"
	"fmt"
	"net/http"

	"github.com/ncxton/potaco/internal/adapter"
)

func (a *Adapter) DiscoverModels(ctx context.Context) (models []adapter.Model, err error) {
	return nil, adapter.ErrDiscoveryFailed
}

func (a *Adapter) Verify(ctx context.Context) (err error) {
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, a.modelsURL(), nil)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	httpReq.Header.Set("Authorization", a.AuthHeader(a.apiKey))

	resp, err := a.http.Do(httpReq)
	if err != nil {
		return fmt.Errorf("verify: %w", err)
	}
	defer func() {
		if closeErr := resp.Body.Close(); closeErr != nil && err == nil {
			err = fmt.Errorf("close response body: %w", closeErr)
		}
	}()

	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return fmt.Errorf("invalid API key (HTTP %d)", resp.StatusCode)
	}
	if resp.StatusCode >= http.StatusBadRequest {
		return fmt.Errorf("verification failed (HTTP %d)", resp.StatusCode)
	}
	return nil
}
