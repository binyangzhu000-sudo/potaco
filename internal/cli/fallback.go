package cli

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"regexp"
	"sort"
	"strings"

	"github.com/ncxton/potaco/internal/adapter"
	"github.com/ncxton/potaco/internal/auth"
	"github.com/ncxton/potaco/internal/config"
	"github.com/spf13/cobra"
)

var httpStatusPattern = regexp.MustCompile(`HTTP ([0-9]{3})`)

func resolveFallbackProviders(cmd *cobra.Command, mgr *auth.AuthManager, cfg *config.MultiProviderConfig, primary *resolvedConfig) []*resolvedConfig {
	if !fallbackAllowed(cmd) || cfg == nil || primary == nil || primary.Model == "" {
		return nil
	}

	names := make([]string, 0, len(cfg.Providers))
	for name, pc := range cfg.Providers {
		if name == primary.ProviderName || !similarModelID(primary.Model, pc.Model) {
			continue
		}
		names = append(names, name)
	}
	sort.Strings(names)

	fallbacks := make([]*resolvedConfig, 0, len(names))
	for _, name := range names {
		resolved, err := resolveFallbackProvider(cmd, mgr, cfg, name)
		if err == nil {
			fallbacks = append(fallbacks, resolved)
		}
	}
	return fallbacks
}

func fallbackAllowed(cmd *cobra.Command) bool {
	for _, name := range []string{"provider", "base-url", "api-key"} {
		if cmd.Flags().Changed(name) {
			return false
		}
	}
	for _, name := range []string{"POTACO_PROVIDER", "POTACO_BASE_URL", "POTACO_API_KEY"} {
		if os.Getenv(name) != "" {
			return false
		}
	}
	return true
}

func resolveFallbackProvider(cmd *cobra.Command, mgr *auth.AuthManager, cfg *config.MultiProviderConfig, providerName string) (*resolvedConfig, error) {
	pc, ok := cfg.Providers[providerName]
	if !ok || pc.Model == "" {
		return nil, fmt.Errorf("provider %q has no model", providerName)
	}
	apiKey, err := mgr.GetAPIKey(providerName)
	if err != nil {
		return nil, err
	}
	providerType := config.ResolveProviderType(providerName, pc)
	baseURL := resolveBaseURL(cmd, providerName, cfg)
	baseURL, err = validateRuntimeBaseURL(baseURL)
	if err != nil {
		return nil, err
	}
	if config.ProviderRequiresBaseURL(providerName, providerType) && baseURL == "" {
		return nil, fmt.Errorf("provider %q requires base URL", providerName)
	}
	retries, timeout, err := resolveRetriesTimeout(cmd, cfg, providerName)
	if err != nil {
		return nil, err
	}
	opts := adapter.AdapterOpts{BaseURL: baseURL, Retries: retries}
	if timeout > 0 {
		opts.Timeout = timeout
	}
	ad, err := adapter.Get(config.AdapterTypeForProvider(providerName, providerType), apiKey, opts)
	if err != nil {
		return nil, err
	}
	return &resolvedConfig{
		Adapter:      ad,
		ProviderName: providerName,
		Model:        pc.Model,
		BaseURL:      baseURL,
		ModelCanEdit: modelEditCapable(cfg, providerName, pc.Model),
		Parameters:   modelParameters(cfg, providerName, pc.Model),
	}, nil
}

func similarModelID(a, b string) bool {
	a = normalizeModelID(a)
	b = normalizeModelID(b)
	if a == "" || b == "" {
		return false
	}
	if a == b {
		return true
	}
	return modelScoped(a) != modelScoped(b) && modelLeaf(a) == modelLeaf(b)
}

func normalizeModelID(model string) string {
	return strings.Trim(strings.ToLower(model), " /")
}

func modelLeaf(model string) string {
	parts := strings.Split(model, "/")
	return parts[len(parts)-1]
}

func modelScoped(model string) bool {
	return strings.Contains(model, "/")
}

func providerAttempts(primary *resolvedConfig) []*resolvedConfig {
	if primary == nil {
		return nil
	}
	attempts := make([]*resolvedConfig, 0, 1+len(primary.Fallbacks))
	attempts = append(attempts, primary)
	attempts = append(attempts, primary.Fallbacks...)
	return attempts
}

func transientProviderError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return true
	}
	var netErr net.Error
	if errors.As(err, &netErr) {
		return true
	}
	msg := strings.ToLower(err.Error())
	for _, token := range []string{"timeout", "temporary", "connection refused", "connection reset", "network is unreachable", "no such host", "http request:"} {
		if strings.Contains(msg, token) {
			return true
		}
	}
	matches := httpStatusPattern.FindStringSubmatch(err.Error())
	if len(matches) == 2 {
		switch matches[1] {
		case "408", "409", "425", "429", "500", "502", "503", "504":
			return true
		}
		if strings.HasPrefix(matches[1], "5") {
			return true
		}
	}
	return false
}

func warnProviderFallback(cmd *cobra.Command, from, to string) {
	renderWarningf(cmd.ErrOrStderr(), "Provider '%s' failed; trying '%s'.", displayProviderName(from), displayProviderName(to))
}

type generateResult struct {
	response *adapter.GenerateResponse
	provider *resolvedConfig
	request  adapter.GenerateRequest
}

func generateWithFallback(cmd *cobra.Command, primary *resolvedConfig, prompt string) (generateResult, error) {
	attempts := providerAttempts(primary)
	var lastErr error
	for i, attempt := range attempts {
		params := generationParametersFromFlags(cmd, attempt.Parameters)
		warnUnsupportedGenerateParameters(cmd, attempt.Adapter.Name(), params)
		req := adapter.GenerateRequest{
			Prompt:         prompt,
			Model:          attempt.Model,
			Size:           params.Size,
			Quality:        params.Quality,
			N:              params.N,
			ResponseFormat: params.ResponseFormat,
			Seed:           params.Seed,
			GuidanceScale:  params.GuidanceScale,
			NegativePrompt: params.NegativePrompt,
		}

		sp := startSpinner(cmd, fmt.Sprintf("Generating image with %s...", displayProviderName(attempt.ProviderName)))
		resp, err := attempt.Adapter.Generate(context.Background(), req)
		sp.stop()
		if err == nil {
			return generateResult{response: resp, provider: attempt, request: req}, nil
		}
		lastErr = err
		if i == len(attempts)-1 || !transientProviderError(err) {
			return generateResult{}, err
		}
		warnProviderFallback(cmd, attempt.ProviderName, attempts[i+1].ProviderName)
	}
	return generateResult{}, lastErr
}

type editInput struct {
	prompt       string
	imagePath    string
	maskPath     string
	extendedSize string
}

type editResult struct {
	response *adapter.GenerateResponse
	provider *resolvedConfig
	request  adapter.EditRequest
}

func editWithFallback(cmd *cobra.Command, primary *resolvedConfig, input editInput) (editResult, error) {
	attempts := editAttempts(primary)
	var lastErr error
	for i, attempt := range attempts {
		params := editParametersFromFlags(cmd, attempt.Parameters)
		warnUnsupportedEditParameters(cmd, attempt.Adapter.Name(), params)
		size := params.Size
		if input.extendedSize != "" {
			size = input.extendedSize
		}
		req := adapter.EditRequest{
			Prompt:         input.prompt,
			Model:          attempt.Model,
			N:              params.N,
			Size:           size,
			ResponseFormat: params.ResponseFormat,
			ImagePath:      input.imagePath,
			MaskPath:       input.maskPath,
		}

		sp := startSpinner(cmd, fmt.Sprintf("Editing image with %s...", displayProviderName(attempt.ProviderName)))
		resp, err := attempt.Adapter.Edit(context.Background(), req)
		sp.stop()
		if err == nil {
			return editResult{response: resp, provider: attempt, request: req}, nil
		}
		lastErr = err
		if i == len(attempts)-1 || !transientProviderError(err) {
			return editResult{}, err
		}
		warnProviderFallback(cmd, attempt.ProviderName, attempts[i+1].ProviderName)
	}
	return editResult{}, lastErr
}

func editAttempts(primary *resolvedConfig) []*resolvedConfig {
	attempts := providerAttempts(primary)
	filtered := make([]*resolvedConfig, 0, len(attempts))
	for i, attempt := range attempts {
		if i == 0 || attempt.Adapter.SupportsEdit() && attempt.ModelCanEdit {
			filtered = append(filtered, attempt)
		}
	}
	return filtered
}
