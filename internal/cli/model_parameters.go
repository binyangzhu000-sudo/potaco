package cli

import (
	"github.com/ncxton/potaco/internal/config"
	"github.com/spf13/cobra"
)

func generationParametersFromFlags(cmd *cobra.Command, params config.ModelParameters) config.ModelParameters {
	if cmd.Flags().Changed("size") {
		params.Size = flagString(cmd, "size")
	}
	if cmd.Flags().Changed("quality") {
		params.Quality = flagString(cmd, "quality")
	}
	if cmd.Flags().Changed("n") {
		params.N = flagInt(cmd, "n")
	}
	if cmd.Flags().Changed("response-format") {
		params.ResponseFormat = flagString(cmd, "response-format")
	}
	if cmd.Flags().Changed("seed") {
		params.Seed = flagInt(cmd, "seed")
	}
	if cmd.Flags().Changed("guidance-scale") {
		params.GuidanceScale = flagFloat64(cmd, "guidance-scale")
	}
	if cmd.Flags().Changed("negative-prompt") {
		params.NegativePrompt = flagString(cmd, "negative-prompt")
	}
	return params.WithDefaults()
}

func editParametersFromFlags(cmd *cobra.Command, params config.ModelParameters) config.ModelParameters {
	if cmd.Flags().Changed("size") {
		params.Size = flagString(cmd, "size")
	}
	if cmd.Flags().Changed("n") {
		params.N = flagInt(cmd, "n")
	}
	if cmd.Flags().Changed("response-format") {
		params.ResponseFormat = flagString(cmd, "response-format")
	}
	return params.WithDefaults()
}

func warnUnsupportedGenerateParameters(cmd *cobra.Command, providerName string, params config.ModelParameters) {
	switch providerName {
	case "openai", "custom":
		return
	}
	defaults := config.DefaultModelParameters()
	if cmd.Flags().Changed("quality") || params.Quality != defaults.Quality {
		renderWarning(cmd.ErrOrStderr(), "Parameter quality is configured but not applied to generation requests for this provider.")
	}
	if cmd.Flags().Changed("response-format") || params.ResponseFormat != defaults.ResponseFormat {
		renderWarning(cmd.ErrOrStderr(), "Parameter response_format is configured but not applied to generation requests for this provider.")
	}
}

func warnUnsupportedEditParameters(cmd *cobra.Command, providerName string, params config.ModelParameters) {
	var ignored []string
	if params.Quality != "" && params.Quality != config.DefaultModelParameters().Quality {
		ignored = append(ignored, "quality")
	}
	if providerName == "fal" && params.ResponseFormat != "" && params.ResponseFormat != config.DefaultModelParameters().ResponseFormat {
		ignored = append(ignored, "response_format")
	}
	if params.Seed != 0 {
		ignored = append(ignored, "seed")
	}
	if params.GuidanceScale != 0 {
		ignored = append(ignored, "guidance_scale")
	}
	if params.NegativePrompt != "" {
		ignored = append(ignored, "negative_prompt")
	}
	for _, name := range ignored {
		renderWarningf(cmd.ErrOrStderr(), "Parameter %s is configured but not applied to edit requests.", name)
	}
}
