package cli

import (
	"fmt"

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

func warnUnsupportedEditParameters(cmd *cobra.Command, params config.ModelParameters) {
	var ignored []string
	if params.Quality != "" && params.Quality != config.DefaultModelParameters().Quality {
		ignored = append(ignored, "quality")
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
		fmt.Fprintf(cmd.ErrOrStderr(), "%s Parameter %s is configured but not applied to edit requests.\n", iconWarning, name)
	}
}
