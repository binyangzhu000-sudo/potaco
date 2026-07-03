package tui

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/ncxton/potaco/internal/adapter"
	"github.com/ncxton/potaco/internal/auth"
	"github.com/ncxton/potaco/internal/config"
)

// RunAuthAdd launches the interactive auth add flow.
// It prompts for an API key, verifies the provider, discovers models,
// lets the user pick a model, and stores the credential.
// If providerName is empty, shows a provider picker first.
func RunAuthAdd(providerName string) error {
	providerName, err := ensureProvider(providerName)
	if err != nil {
		return normalizeCancel(err)
	}
	if providerName == "" {
		return nil
	}
	providerType, err := ensureProviderType(providerName)
	if err != nil {
		return normalizeCancel(err)
	}

	baseURL, err := promptBaseURL(providerName, providerType)
	if err != nil {
		return normalizeCancel(err)
	}

	apiKey, err := promptAPIKey(providerName)
	if err != nil {
		return normalizeCancel(err)
	}

	ad, err := adapter.Get(config.AdapterTypeForProvider(providerName, providerType), apiKey, adapter.AdapterOpts{BaseURL: baseURL})
	if err != nil {
		return fmt.Errorf("create adapter: %w", err)
	}

	_ = ad.Verify(context.Background())

	selected := modelSelection{}
	models, discoverErr := ad.DiscoverModels(context.Background())
	if discoverErr != nil {
		printUnableToFindModels()
		modelID, err := promptManualModel()
		if err != nil {
			return normalizeCancel(err)
		}
		selected = modelSelection{ID: modelID}
	} else {
		selected, err = promptModel(providerName, models)
		if err != nil {
			return normalizeCancel(err)
		}
	}

	return addProviderSelection(providerName, providerType, apiKey, baseURL, selected)
}

// normalizeCancel converts errCancelled into a nil error so the CLI exits
// silently after the user aborts a TUI flow.
func normalizeCancel(err error) error {
	if errors.Is(err, errCancelled) {
		return nil
	}
	return err
}

// ensureProvider returns the provider name, prompting for one when the caller
// passes an empty string in interactive mode. In non-interactive mode an empty
// name is an error.
func ensureProvider(providerName string) (string, error) {
	if providerName != "" {
		return providerName, nil
	}
	if !IsInteractive() {
		return "", fmt.Errorf("specify a provider: potaco auth add <provider>")
	}
	return promptProvider()
}

// promptProvider shows a picker with all registered providers.
func promptProvider() (string, error) {
	available := adapter.List()
	if len(available) == 0 {
		return "", fmt.Errorf("no providers available")
	}
	options := make([]promptOption, 0, len(available))
	for _, name := range available {
		options = append(options, promptOption{Label: name, Value: name})
	}
	providerName, err := runSelectPrompt("Select a provider to connect:", options)
	if err != nil {
		if isCancelled(err) {
			printCancelled()
			return "", errCancelled
		}
		return "", fmt.Errorf("provider select: %w", err)
	}
	if providerName == "" {
		return "", err
	}
	return providerName, nil
}

// isKnownProvider reports whether name is a registered provider.
func isKnownProvider(name string) bool {
	return slices.Contains(adapter.List(), name)
}

func ensureProviderType(providerName string) (string, error) {
	if providerName == "custom" {
		return "openai", nil
	}
	if isKnownProvider(providerName) {
		return providerName, nil
	}
	options := []promptOption{
		{Label: "OpenAI", Value: "openai"},
		{Label: "fal", Value: "fal"},
		{Label: "Replicate", Value: "replicate"},
	}
	providerType, err := runSelectPrompt("Select provider type:", options)
	if err != nil {
		if isCancelled(err) {
			printCancelled()
			return "", errCancelled
		}
		return "", fmt.Errorf("provider type select: %w", err)
	}
	if providerType == "" {
		return "", err
	}
	return providerType, nil
}

// promptBaseURL prompts for a base URL when the provider type requires one.
// For other providers it returns an empty string.
func authAddRequiresBaseURL(providerName, providerType string) bool {
	return config.ProviderRequiresBaseURL(providerName, providerType)
}

func promptBaseURL(providerName, providerType string) (string, error) {
	if !authAddRequiresBaseURL(providerName, providerType) {
		return "", nil
	}
	baseURL, err := runInputPrompt("Enter base URL for the provider:", "", false)
	if err != nil {
		if isCancelled(err) {
			printCancelled()
			return "", errCancelled
		}
		return "", fmt.Errorf("base URL input: %w", err)
	}
	baseURL, err = config.NormalizeBaseURL(baseURL)
	if err != nil {
		return "", err
	}
	if config.BaseURLIsInsecureHTTP(baseURL) {
		trusted, err := confirmInsecureBaseURL(baseURL)
		if err != nil {
			return "", err
		}
		if !trusted {
			printCancelled()
			return "", errCancelled
		}
	}
	return baseURL, nil
}

func confirmInsecureBaseURL(baseURL string) (bool, error) {
	trusted, err := runConfirmPrompt(fmt.Sprintf(" Danger: %s uses unencrypted HTTP. Continue only if you trust this URL?", baseURL))
	if err != nil {
		if isCancelled(err) {
			printCancelled()
			return false, errCancelled
		}
		return false, err
	}
	return trusted, nil
}

// promptAPIKey prompts for the provider API key.
func promptAPIKey(providerName string) (string, error) {
	apiKey, err := runInputPrompt(fmt.Sprintf("Enter API key for %s:", providerName), "", true)
	if err != nil {
		if isCancelled(err) {
			printCancelled()
			return "", errCancelled
		}
		return "", fmt.Errorf("key input: %w", err)
	}
	if apiKey == "" {
		return "", fmt.Errorf("API key is required")
	}
	return apiKey, nil
}

// promptModel shows a model picker when discovery succeeds.
func promptModel(providerName string, models []adapter.Model) (modelSelection, error) {
	if len(models) == 0 {
		printUnableToFindModels()
		return modelSelection{}, errCancelled
	}
	return PickModel(providerName, models)
}

func promptManualModel() (string, error) {
	modelID, err := runInputPrompt("Enter model ID:", "", false)
	if err != nil {
		if isCancelled(err) {
			printCancelled()
			return "", errCancelled
		}
		return "", fmt.Errorf("model input: %w", err)
	}
	modelID = strings.TrimSpace(modelID)
	if modelID == "" {
		return "", fmt.Errorf("model ID is required")
	}
	return modelID, nil
}

func promptModelEditCapable(modelID string) (bool, error) {
	edit, err := runConfirmPrompt(fmt.Sprintf("Can %s edit images?", modelID))
	if err != nil {
		if isCancelled(err) {
			printCancelled()
			return false, errCancelled
		}
		return false, err
	}
	return edit, nil
}

// addProvider stores the credential and config for the connected provider.
func addProvider(providerName, providerType, apiKey, baseURL, modelID string, edit bool) error {
	return addProviderSelection(providerName, providerType, apiKey, baseURL, modelSelection{ID: modelID, Edit: edit})
}

func addProviderSelection(providerName, providerType, apiKey, baseURL string, selected modelSelection) error {
	mgr, err := auth.New()
	if err != nil {
		return fmt.Errorf("init auth: %w", err)
	}
	if err := mgr.AddProvider(providerName, providerType, apiKey); err != nil {
		return fmt.Errorf("add provider: %w", err)
	}
	if baseURL != "" {
		if err := mgr.SetBaseURL(providerName, baseURL); err != nil {
			return fmt.Errorf("set base URL: %w", err)
		}
	}
	if selected.ID != "" {
		if err := mgr.SetActiveProvider(providerName, selected.ID); err != nil {
			return fmt.Errorf("set model: %w", err)
		}
		if err := mgr.SetModelEdit(providerName, selected.ID, selected.Edit); err != nil {
			return fmt.Errorf("set model edit capability: %w", err)
		}
		if selected.DisplayName != "" || selected.Custom {
			if err := mgr.SetModelMetadata(providerName, selected.ID, selected.DisplayName, selected.Custom); err != nil {
				return fmt.Errorf("set model metadata: %w", err)
			}
		}
		if selected.Parameters != (config.ModelParameters{}) {
			if err := mgr.SetModelParameters(providerName, selected.ID, selected.Parameters); err != nil {
				return fmt.Errorf("set model parameters: %w", err)
			}
		}
	}
	printSuccess("Provider '%s' added successfully.", providerName)
	return nil
}
