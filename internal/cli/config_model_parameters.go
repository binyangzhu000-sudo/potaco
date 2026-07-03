package cli

import (
	"fmt"
	"strconv"

	"github.com/ncxton/potaco/internal/config"
)

func setProviderModelParameterValue(cfg *config.MultiProviderConfig, providerName, modelID, field, value string) error {
	if cfg.Providers == nil {
		cfg.Providers = make(map[string]config.ProviderConfig)
	}
	pc, ok := cfg.Providers[providerName]
	if !ok {
		return fmt.Errorf("provider %q is not configured. Use 'potaco auth add %s' first", providerName, providerName)
	}
	if pc.Models == nil {
		pc.Models = make(map[string]config.ModelConfig)
	}
	mc := pc.Models[modelID]
	var err error
	switch field {
	case "size":
		mc.Parameters.Size = value
	case "quality":
		mc.Parameters.Quality = value
	case "n":
		mc.Parameters.N, err = strconv.Atoi(value)
	case "response_format":
		mc.Parameters.ResponseFormat = value
	case "seed":
		mc.Parameters.Seed, err = strconv.Atoi(value)
	case "guidance_scale":
		mc.Parameters.GuidanceScale, err = strconv.ParseFloat(value, 64)
	case "negative_prompt":
		mc.Parameters.NegativePrompt = value
	default:
		return fmt.Errorf("unknown model parameter %q", field)
	}
	if err != nil {
		return fmt.Errorf("model parameter %s has invalid value %q: %w", field, value, err)
	}
	pc.Models[modelID] = mc
	cfg.Providers[providerName] = pc
	return nil
}
