package cli

import (
	"context"
	"errors"
	"fmt"

	"github.com/ncxton/potaco/internal/adapter"
	"github.com/ncxton/potaco/internal/auth"
	"github.com/ncxton/potaco/internal/config"
	"github.com/ncxton/potaco/internal/tui"
	"github.com/spf13/cobra"
)

var useCmd = &cobra.Command{
	Use:   "use [provider]",
	Short: "Switch the active provider and optionally set the model",
	Args:  cobra.MaximumNArgs(1),
	RunE:  runUse,
}

func init() {
	useCmd.Flags().String("model", "", "set the model for this provider")
	rootCmd.AddCommand(useCmd)
}

func runUse(cmd *cobra.Command, args []string) error {
	if len(args) == 0 {
		if tui.IsInteractive() {
			return tui.RunUsePicker()
		}
		return configError(fmt.Errorf("specify a provider: potaco use <provider>"))
	}

	providerName := args[0]
	model, _ := cmd.Flags().GetString("model")

	mgr, err := auth.New()
	if err != nil {
		return configError(fmt.Errorf("init auth: %w", err))
	}

	if model != "" {
		if err := validateUseModel(cmd, mgr, providerName, model); err != nil {
			return err
		}
	}

	if err := mgr.SetActiveProvider(providerName, model); err != nil {
		return configError(fmt.Errorf("switch provider: %w", err))
	}

	if model != "" {
		renderSuccessf(cmd.OutOrStdout(), "Switched to provider '%s' with model '%s'.", displayProviderName(providerName), model)
	} else {
		renderSuccessf(cmd.OutOrStdout(), "Switched to provider '%s'.", displayProviderName(providerName))
	}
	return nil
}

func validateUseModel(cmd *cobra.Command, mgr *auth.AuthManager, providerName, model string) error {
	apiKey, err := resolveAPIKey(cmd, mgr, providerName)
	if err != nil {
		return err
	}
	cfg, _ := mgr.LoadConfig()
	pc := config.ProviderConfig{}
	if cfg != nil {
		if configured, ok := cfg.Providers[providerName]; ok {
			pc = configured
		}
	}
	providerType := config.ResolveProviderType(providerName, pc)
	baseURL := resolveBaseURL(cmd, providerName, cfg)
	baseURL, err = validateDiscoveryBaseURL(baseURL)
	if err != nil {
		return err
	}
	if config.ProviderRequiresBaseURL(providerName, providerType) && baseURL == "" {
		return configUserErr(
			"A base URL is required for this provider.",
			fmt.Sprintf("Use POTACO_BASE_URL or run 'potaco config set providers.%s.base_url <url>'.", providerName),
			fmt.Errorf("base URL required for provider %s", providerName),
		)
	}
	ad, err := adapter.Get(config.AdapterTypeForProvider(providerName, providerType), apiKey, adapter.AdapterOpts{BaseURL: baseURL})
	if err != nil {
		return configUserErr(
			fmt.Sprintf("Could not connect to provider '%s'.", providerName),
			"Check that the provider name is correct. Use 'potaco auth list' to see connected providers.",
			fmt.Errorf("create adapter: %w", err),
		)
	}
	models, err := ad.DiscoverModels(context.Background())
	if err != nil {
		if errors.Is(err, adapter.ErrDiscoveryFailed) {
			return nil
		}
		return apiUserErr(
			"Could not discover models.",
			"Check your API key, base URL, and network connection.",
			fmt.Errorf("discover models: %w", err),
		)
	}
	for _, discovered := range models {
		if discovered.ID == model {
			return nil
		}
	}
	return configUserErr(
		fmt.Sprintf("Model '%s' was not found for provider '%s'.", model, providerName),
		"Run 'potaco models list <provider>' to see available image generation models.",
		fmt.Errorf("model %q not found for provider %s", model, providerName),
	)
}
