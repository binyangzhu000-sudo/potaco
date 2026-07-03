package config

const CurrentSchemaVersion = 3

// ProviderConfig holds per-provider settings in the multi-provider config format.
// Timeout is stored in seconds (plain integer in YAML) so users do not need
// to add unit suffixes like "s" or "m".
type ProviderConfig struct {
	Type    string                 `yaml:"type,omitempty"`
	Model   string                 `yaml:"model"`
	BaseURL string                 `yaml:"base_url,omitempty"`
	Models  map[string]ModelConfig `yaml:"models,omitempty"`
	Retries int                    `yaml:"retries"`
	Timeout int                    `yaml:"timeout"`
}

type ModelConfig struct {
	Edit        bool            `yaml:"edit"`
	DisplayName string          `yaml:"display_name,omitempty"`
	Custom      bool            `yaml:"custom,omitempty"`
	Parameters  ModelParameters `yaml:"parameters,omitempty"`
}

type ModelParameters struct {
	Size           string  `yaml:"size,omitempty"`
	Quality        string  `yaml:"quality,omitempty"`
	N              int     `yaml:"n,omitempty"`
	ResponseFormat string  `yaml:"response_format,omitempty"`
	Seed           int     `yaml:"seed,omitempty"`
	GuidanceScale  float64 `yaml:"guidance_scale,omitempty"`
	NegativePrompt string  `yaml:"negative_prompt,omitempty"`
}

func DefaultModelParameters() ModelParameters {
	return ModelParameters{
		Size:           "1024x1024",
		Quality:        "auto",
		N:              1,
		ResponseFormat: "b64_json",
	}
}

func (p ModelParameters) WithDefaults() ModelParameters {
	defaults := DefaultModelParameters()
	if p.Size == "" {
		p.Size = defaults.Size
	}
	if p.Quality == "" {
		p.Quality = defaults.Quality
	}
	if p.N == 0 {
		p.N = defaults.N
	}
	if p.ResponseFormat == "" {
		p.ResponseFormat = defaults.ResponseFormat
	}
	return p
}

// MultiProviderConfig is the v2 config format supporting multiple providers
// with separate credentials and an active provider/model selector.
type MultiProviderConfig struct {
	SchemaVersion  int                       `yaml:"schema_version,omitempty"`
	AutoUpdate     *bool                     `yaml:"auto_update,omitempty"`
	ActiveProvider string                    `yaml:"active_provider"`
	ActiveModel    string                    `yaml:"active_model"`
	Providers      map[string]ProviderConfig `yaml:"providers"`
}

func (c *MultiProviderConfig) AutoUpdateEnabled() bool {
	return c == nil || c.AutoUpdate == nil || *c.AutoUpdate
}
