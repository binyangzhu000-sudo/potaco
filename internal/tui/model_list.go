package tui

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/ncxton/potaco/internal/adapter"
	"github.com/ncxton/potaco/internal/auth"
	"github.com/ncxton/potaco/internal/config"
)

type modelSelection struct {
	ID          string
	DisplayName string
	Edit        bool
	Custom      bool
	Parameters  config.ModelParameters
}

// modelPicker selects a model from the discovered list. It is abstracted so
// tests can substitute a deterministic picker for the interactive Bubble Tea
// component.
type modelPicker func(providerName string, models []adapter.Model) (modelSelection, error)

// RunModelList launches the interactive model list for the given provider.
// If providerName is empty, it uses the active provider from auth config.
// If apiKey is empty, it retrieves it from the credential store.
// If baseURL is empty, it resolves it from the provider config.
// The selected model is persisted via SetActiveProvider.
func RunModelList(providerName, apiKey, baseURL string) error {
	return runModelListWithPicker(providerName, apiKey, baseURL, PickModel)
}

func runModelListWithPicker(providerName, apiKey, baseURL string, picker modelPicker) error {
	mgr, err := auth.New()
	if err != nil {
		return fmt.Errorf("init auth: %w", err)
	}

	if providerName == "" {
		providerName, _, err = mgr.GetActiveProvider()
		if err != nil || providerName == "" {
			return fmt.Errorf("no active provider. Use 'potaco auth add <provider>' to connect one")
		}
	}

	if apiKey == "" {
		apiKey, err = mgr.GetAPIKey(providerName)
		if err != nil {
			return fmt.Errorf("provider %q is not connected. Use 'potaco auth add %s' first", providerName, providerName)
		}
	}

	cfg, _ := mgr.LoadConfig()
	pc := config.ProviderConfig{}
	if cfg != nil {
		if configured, ok := cfg.Providers[providerName]; ok {
			pc = configured
			if baseURL == "" && configured.BaseURL != "" {
				baseURL = configured.BaseURL
			}
		}
	}
	providerType := config.ResolveProviderType(providerName, pc)
	if baseURL != "" {
		baseURL, err = config.NormalizeBaseURL(baseURL)
		if err != nil {
			return err
		}
		if config.BaseURLIsInsecureHTTP(baseURL) {
			trusted, err := confirmInsecureBaseURL(baseURL)
			if err != nil {
				return err
			}
			if !trusted {
				printCancelled()
				return nil
			}
		}
	}
	if config.ProviderRequiresBaseURL(providerName, providerType) && baseURL == "" {
		return fmt.Errorf("base URL required for provider %s", providerName)
	}

	ad, err := adapter.Get(config.AdapterTypeForProvider(providerName, providerType), apiKey, adapter.AdapterOpts{BaseURL: baseURL})
	if err != nil {
		return fmt.Errorf("create adapter: %w", err)
	}

	models, err := ad.DiscoverModels(context.Background())
	if err != nil {
		return fmt.Errorf("discover models: %w", err)
	}
	if len(models) == 0 {
		return fmt.Errorf("no models found for %s", providerName)
	}

	selected, err := picker(providerName, models)
	if err != nil {
		if isCancelled(err) {
			printCancelled()
			return nil
		}
		return err
	}
	if selected.ID == "" {
		return nil
	}

	if err := mgr.SetActiveProvider(providerName, selected.ID); err != nil {
		return fmt.Errorf("set active provider: %w", err)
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
	printSuccess("Switched to model '%s'.", selected.ID)
	return nil
}

// PickModel renders a Bubble Tea search program listing the
// discovered models and returns the selected model ID. The user can
// type to filter the list in real-time and navigate with arrow keys.
// Returns errCancelled if the user cancels with Esc or Ctrl-C.
// Returns an empty string when the filter matches no models and the user
// presses Enter.
func PickModel(providerName string, models []adapter.Model) (modelSelection, error) {
	m := newSearchModel(providerName, models)
	p := newPromptProgram(m)
	result, err := p.Run()
	if err != nil {
		return modelSelection{}, fmt.Errorf("model search: %w", err)
	}
	if sm, ok := result.(*searchModel); ok {
		if sm.quitted {
			return modelSelection{}, errCancelled
		}
		if sm.selected == "" {
			return modelSelection{}, nil
		}
		if sm.selected == customModelSentinel {
			return promptCustomModel()
		}
		edit, err := promptModelEditCapable(sm.selected)
		if err != nil {
			return modelSelection{}, err
		}
		selected := sm.selectedModel()
		return modelSelection{
			ID:          sm.selected,
			DisplayName: selected.DisplayName,
			Edit:        edit,
		}, nil
	}
	return modelSelection{}, fmt.Errorf("unexpected model type")
}

func promptCustomModel() (modelSelection, error) {
	modelID, err := promptManualModel()
	if err != nil {
		return modelSelection{}, err
	}
	modelID, err = confirmOpenRouterModelSuggestion(modelID)
	if err != nil {
		return modelSelection{}, err
	}
	displayName, err := runInputPrompt("Enter display name:", modelID, false)
	if err != nil {
		if isCancelled(err) {
			printCancelled()
			return modelSelection{}, errCancelled
		}
		return modelSelection{}, fmt.Errorf("display name input: %w", err)
	}
	displayName = strings.TrimSpace(displayName)
	if displayName == "" {
		displayName = modelID
	}
	displayName = ensureCustomDisplayName(displayName)

	edit, err := promptModelEditCapable(modelID)
	if err != nil {
		return modelSelection{}, err
	}
	tweak, err := runConfirmPrompt("Tweak advanced settings?")
	if err != nil {
		if isCancelled(err) {
			printCancelled()
			return modelSelection{}, errCancelled
		}
		return modelSelection{}, err
	}
	if tweak {
		params, err := promptModelParameters(config.DefaultModelParameters())
		if err != nil {
			return modelSelection{}, err
		}
		return modelSelection{ID: modelID, DisplayName: displayName, Edit: edit, Custom: true, Parameters: params}, nil
	}

	return modelSelection{ID: modelID, DisplayName: displayName, Edit: edit, Custom: true}, nil
}

func confirmOpenRouterModelSuggestion(modelID string) (string, error) {
	models, err := adapter.OpenRouterImageModels(context.Background(), http.DefaultClient)
	if err != nil {
		return modelID, nil
	}
	ids := make(map[string]bool, len(models)*2)
	for _, model := range models {
		ids[model.ID] = true
		ids[adapter.SuffixModelID(model.ID)] = true
	}
	if ids[modelID] {
		return modelID, nil
	}
	suggestion, ok := adapter.BestOpenRouterImageModelMatch(modelID, models)
	if !ok {
		return modelID, nil
	}
	replace, err := runConfirmPrompt(fmt.Sprintf(" Model %q was not found on OpenRouter. Use %q instead?", modelID, suggestion.ID))
	if err != nil {
		if isCancelled(err) {
			printCancelled()
			return "", errCancelled
		}
		return "", err
	}
	if replace {
		return suggestion.ID, nil
	}
	return modelID, nil
}

func ensureCustomDisplayName(displayName string) string {
	if strings.HasSuffix(displayName, " [Custom]") {
		return displayName
	}
	return displayName + " [Custom]"
}
