package tui

import (
	"fmt"
	"strings"

	"github.com/ncxton/potaco/internal/config"
)

func promptModelParameters(defaults config.ModelParameters) (config.ModelParameters, error) {
	params := defaults
	var err error
	if params.Size, err = promptParameterString("Image size:", defaults.Size); err != nil {
		return config.ModelParameters{}, err
	}
	if params.Quality, err = promptParameterString("Quality:", defaults.Quality); err != nil {
		return config.ModelParameters{}, err
	}
	if params.N, err = promptParameterInt("Number of images:", defaults.N); err != nil {
		return config.ModelParameters{}, err
	}
	if params.ResponseFormat, err = promptParameterString("Response format:", defaults.ResponseFormat); err != nil {
		return config.ModelParameters{}, err
	}
	if params.Seed, err = promptParameterInt("Seed:", defaults.Seed); err != nil {
		return config.ModelParameters{}, err
	}
	if params.GuidanceScale, err = promptParameterFloat("Guidance scale:", defaults.GuidanceScale); err != nil {
		return config.ModelParameters{}, err
	}
	if params.NegativePrompt, err = promptParameterString("Negative prompt:", defaults.NegativePrompt); err != nil {
		return config.ModelParameters{}, err
	}
	return params, nil
}

func promptParameterString(label, value string) (string, error) {
	got, err := runInputPrompt(label, value, false)
	if err != nil {
		if isCancelled(err) {
			printCancelled()
			return "", errCancelled
		}
		return "", err
	}
	got = strings.TrimSpace(got)
	if got == "" {
		return value, nil
	}
	return got, nil
}

func promptParameterInt(label string, value int) (int, error) {
	raw, err := promptParameterString(label, fmt.Sprintf("%d", value))
	if err != nil {
		return 0, err
	}
	var out int
	if _, err := fmt.Sscanf(raw, "%d", &out); err != nil {
		return 0, fmt.Errorf("%s must be a number", label)
	}
	return out, nil
}

func promptParameterFloat(label string, value float64) (float64, error) {
	raw, err := promptParameterString(label, fmt.Sprintf("%g", value))
	if err != nil {
		return 0, err
	}
	var out float64
	if _, err := fmt.Sscanf(raw, "%f", &out); err != nil {
		return 0, fmt.Errorf("%s must be a number", label)
	}
	return out, nil
}
