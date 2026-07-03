package adapter

import "testing"

func TestBestOpenRouterImageModelMatch_acceptsSuffixOrCloseMatch(t *testing.T) {
	models := []OpenRouterModel{
		{ID: "openai/gpt-image-2", DisplayName: "GPT Image 2"},
		{ID: "openrouter/image-model", DisplayName: "Image Model"},
	}

	got, ok := BestOpenRouterImageModelMatch("image-modl", models)
	if !ok {
		t.Fatal("expected best match")
	}
	if got.ID != "openrouter/image-model" {
		t.Fatalf("match = %q, want openrouter/image-model", got.ID)
	}
}

func TestBestOpenRouterImageModelMatch_rejectsDistantMatch(t *testing.T) {
	models := []OpenRouterModel{{ID: "openai/gpt-image-2"}}

	if got, ok := BestOpenRouterImageModelMatch("totally-different", models); ok {
		t.Fatalf("match = %+v, want no match", got)
	}
}
