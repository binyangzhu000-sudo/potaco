package tui

import (
	"fmt"
	"strings"

	"github.com/ncxton/potaco/internal/auth"
)

// RunUsePicker launches the interactive provider/model picker. It lists all
// connected providers, lets the user select one, optionally change its model,
// and sets the result as the active provider.
func RunUsePicker() error {
	mgr, err := auth.New()
	if err != nil {
		return fmt.Errorf("init auth: %w", err)
	}

	providers := mgr.List()
	if len(providers) == 0 {
		return fmt.Errorf("no providers connected. Use 'potaco auth add <provider>' to connect one")
	}

	providerName, err := pickProvider(providers)
	if err != nil {
		if isCancelled(err) {
			return nil
		}
		return err
	}
	if providerName == "" {
		return nil
	}

	modelID, err := pickModel(providers, providerName)
	if err != nil {
		if isCancelled(err) {
			return nil
		}
		return err
	}

	if err := mgr.SetActiveProvider(providerName, modelID); err != nil {
		return fmt.Errorf("set active provider: %w", err)
	}

	printSuccess("Switched to provider '%s'.", displayProviderName(providerName))
	return nil
}

// pickProvider renders a provider prompt and returns the
// chosen provider name.
func pickProvider(providers []auth.ProviderInfo) (string, error) {
	options := make([]promptOption, 0, len(providers))
	for _, p := range providers {
		label := displayProviderName(p.Name)
		if p.IsActive {
			label += " (active)"
		}
		label += " - " + p.Model
		options = append(options, promptOption{Label: label, Value: p.Name})
	}

	providerName, err := runSelectPrompt("Select a provider:", options)
	if err != nil {
		if isCancelled(err) {
			printCancelled()
			return "", errCancelled
		}
		return "", fmt.Errorf("provider select: %w", err)
	}
	return providerName, nil
}

// pickModel asks whether to change the model for the selected provider and,
// if so, prompts for the new model ID. It returns the model to set, or an
// empty string to keep the existing configured model.
func pickModel(providers []auth.ProviderInfo, providerName string) (string, error) {
	changeModel, err := runConfirmPrompt("Change the model for this provider?")
	if err != nil {
		if isCancelled(err) {
			printCancelled()
			return "", errCancelled
		}
		return "", fmt.Errorf("confirm model change: %w", err)
	}

	if !changeModel {
		return "", nil
	}

	modelID := currentModel(providers, providerName)
	modelID, err = runInputPrompt("Enter model ID:", modelID, false)
	if err != nil {
		if isCancelled(err) {
			printCancelled()
			return "", errCancelled
		}
		return "", fmt.Errorf("model input: %w", err)
	}
	return modelID, nil
}

// currentModel returns the configured model for providerName, or an empty
// string if the provider is not found.
func currentModel(providers []auth.ProviderInfo, providerName string) string {
	for _, p := range providers {
		if p.Name == providerName {
			return p.Model
		}
	}
	return ""
}

func displayProviderName(name string) string {
	if strings.EqualFold(name, "fal") {
		return "Fal"
	}
	return name
}
