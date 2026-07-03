package tui

import "testing"

func TestPromptCustomModelStoresCustomSuffixAndDefaultsEdit(t *testing.T) {
	oldInputPrompt := runInputPrompt
	oldConfirmPrompt := runConfirmPrompt
	t.Cleanup(func() {
		runInputPrompt = oldInputPrompt
		runConfirmPrompt = oldConfirmPrompt
	})

	inputs := []string{"custom/image-model", "Friendly Image"}
	runInputPrompt = func(label, value string, secret bool) (string, error) {
		if len(inputs) == 0 {
			t.Fatalf("unexpected input prompt %q", label)
		}
		out := inputs[0]
		inputs = inputs[1:]
		return out, nil
	}
	runConfirmPrompt = func(label string) (bool, error) {
		if label == "Can custom/image-model edit images?" {
			return true, nil
		}
		return false, nil
	}

	selected, err := promptCustomModel()
	if err != nil {
		t.Fatalf("promptCustomModel: %v", err)
	}
	if selected.ID != "custom/image-model" {
		t.Fatalf("id = %q, want custom/image-model", selected.ID)
	}
	if selected.DisplayName != "Friendly Image [Custom]" {
		t.Fatalf("display name = %q, want Friendly Image [Custom]", selected.DisplayName)
	}
	if !selected.Custom {
		t.Fatal("custom flag = false, want true")
	}
	if !selected.Edit {
		t.Fatal("edit = false, want default true")
	}
}

func TestPromptCustomModelCanTweakAdvancedParameters(t *testing.T) {
	oldInputPrompt := runInputPrompt
	oldConfirmPrompt := runConfirmPrompt
	t.Cleanup(func() {
		runInputPrompt = oldInputPrompt
		runConfirmPrompt = oldConfirmPrompt
	})

	inputs := []string{"custom/private-art-model", "", "1536x1024", "high", "2", "url", "42", "7.5", "blurry"}
	runInputPrompt = func(label, value string, secret bool) (string, error) {
		if len(inputs) == 0 {
			t.Fatalf("unexpected input prompt %q", label)
		}
		out := inputs[0]
		inputs = inputs[1:]
		return out, nil
	}
	confirmCount := 0
	runConfirmPrompt = func(label string) (bool, error) {
		confirmCount++
		return true, nil
	}

	selected, err := promptCustomModel()
	if err != nil {
		t.Fatalf("promptCustomModel: %v", err)
	}
	if confirmCount < 2 {
		t.Fatalf("confirm prompts = %d, want advanced and edit prompts", confirmCount)
	}
	if selected.DisplayName != "custom/private-art-model [Custom]" {
		t.Fatalf("display name = %q, want default id suffix", selected.DisplayName)
	}
	params := selected.Parameters
	if params.Size != "1536x1024" || params.Quality != "high" || params.N != 2 ||
		params.ResponseFormat != "url" || params.Seed != 42 ||
		params.GuidanceScale != 7.5 || params.NegativePrompt != "blurry" {
		t.Fatalf("parameters = %+v, want configured values", params)
	}
}

func TestPromptCustomModelCanUseOpenRouterSuggestion(t *testing.T) {
	oldInputPrompt := runInputPrompt
	oldConfirmPrompt := runConfirmPrompt
	t.Cleanup(func() {
		runInputPrompt = oldInputPrompt
		runConfirmPrompt = oldConfirmPrompt
	})

	inputs := []string{"image-modl", ""}
	runInputPrompt = func(label, value string, secret bool) (string, error) {
		if len(inputs) == 0 {
			t.Fatalf("unexpected input prompt %q", label)
		}
		out := inputs[0]
		inputs = inputs[1:]
		return out, nil
	}
	confirmCount := 0
	runConfirmPrompt = func(label string) (bool, error) {
		confirmCount++
		return confirmCount == 1, nil
	}

	selected, err := promptCustomModel()
	if err != nil {
		t.Fatalf("promptCustomModel: %v", err)
	}
	if selected.ID != "openrouter/image-model" {
		t.Fatalf("id = %q, want OpenRouter suggestion", selected.ID)
	}
	if selected.DisplayName != "openrouter/image-model [Custom]" {
		t.Fatalf("display name = %q, want default suggested id suffix", selected.DisplayName)
	}
}
