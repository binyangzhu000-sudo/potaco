package cli

import (
	"fmt"
	"strings"
	"time"

	"github.com/ncxton/potaco/internal/adapter"
	"github.com/ncxton/potaco/internal/stats"
	"github.com/spf13/cobra"
)

var genCmd = &cobra.Command{
	Use:   "gen",
	Short: "Generate images from a text prompt",
	RunE:  runGen,
}

func init() {
	genCmd.Flags().StringP("prompt", "p", "", "text description of the desired image(s)")
	_ = genCmd.MarkFlagRequired("prompt")

	genCmd.Flags().String("model", "", "model to use (e.g., gpt-image-2)")
	genCmd.Flags().String("size", "", "override configured image dimensions (WxH)")
	genCmd.Flags().String("quality", "", "override configured image quality")
	genCmd.Flags().Int("n", 0, "override configured number of images")
	genCmd.Flags().Int("seed", 0, "override configured reproducibility seed")
	genCmd.Flags().Float64("guidance-scale", 0, "override configured guidance scale")
	genCmd.Flags().String("negative-prompt", "", "override configured negative prompt")
	genCmd.Flags().String("response-format", "", "override configured response format (url or b64_json)")

	genCmd.Flags().StringP("output", "o", "", "output file path")
	genCmd.Flags().String("output-format", "png", "output format (png or jpeg)")
	genCmd.Flags().Bool("stdout", false, "pipe raw image bytes to stdout")

	genCmd.Flags().String("provider", "", "provider preset (openai, fal, replicate)")
	genCmd.Flags().String("base-url", "", "override API base URL")
	genCmd.Flags().String("api-key", "", "override API key")
	genCmd.Flags().Int("retries", 0, "max retry attempts")
	genCmd.Flags().String("timeout", "", "request timeout in seconds")

	genCmd.Flags().Bool("dry-run", false, "validate and print request payload without calling API")

	rootCmd.AddCommand(genCmd)
}

func runGen(cmd *cobra.Command, args []string) (err error) {
	start := time.Now()
	event := stats.Event{Command: cmd.CommandPath(), Operation: "generate"}
	defer func() {
		event.DurationMS = time.Since(start).Milliseconds()
		event.Success = err == nil
		if err != nil {
			event.Error = err.Error()
		}
		recordStatsEvent(event)
	}()

	prompt := flagString(cmd, "prompt")
	if prompt == "" {
		return configUserErr("A prompt is required.", "Use 'potaco gen --prompt \"your description\"'.", fmt.Errorf("prompt cannot be empty"))
	}

	if !flagBool(cmd, "stdout") {
		outputPath := flagString(cmd, "output")
		if ue := validateOutputPath(outputPath); ue != nil {
			return ue
		}
	}

	resolved, err := resolveAdapterForCommand(cmd)
	if err != nil {
		return err
	}
	model := resolved.Model
	event.Provider = resolved.ProviderName
	event.Model = model
	event.DryRun = flagBool(cmd, "dry-run")
	params := generationParametersFromFlags(cmd, resolved.Parameters)

	req := adapter.GenerateRequest{
		Prompt:         prompt,
		Model:          model,
		Size:           params.Size,
		Quality:        params.Quality,
		N:              params.N,
		ResponseFormat: params.ResponseFormat,
		Seed:           params.Seed,
		GuidanceScale:  params.GuidanceScale,
		NegativePrompt: params.NegativePrompt,
	}

	dryRun := flagBool(cmd, "dry-run")
	if dryRun {
		warnUnsupportedGenerateParameters(cmd, resolved.Adapter.Name(), params)
		var dryRunURL string
		if resolved.Adapter.Name() == "fal" {
			if model != "" {
				dryRunURL = resolved.BaseURL + "/" + model
			} else {
				dryRunURL = resolved.BaseURL + "/<model>"
			}
		} else if resolved.Adapter.Name() == "replicate" {
			if err := validateReplicateDryRunModel(model); err != nil {
				return err
			}
			if model != "" {
				dryRunURL = resolved.BaseURL + "/models/" + model + "/predictions"
			} else {
				dryRunURL = resolved.BaseURL + "/models/<owner>/<model>/predictions"
			}
		} else if strings.HasSuffix(resolved.BaseURL, "/v1") {
			dryRunURL = resolved.BaseURL + "/images/generations"
		} else {
			dryRunURL = resolved.BaseURL + "/v1/images/generations"
		}
		authHeader := resolved.Adapter.AuthHeader("[REDACTED]")
		return printDryRun(cmd, "POST", dryRunURL, "application/json", authHeader, req)
	}

	requestStart := time.Now()
	result, err := generateWithFallback(cmd, resolved, prompt)
	elapsed := time.Since(requestStart)
	if err != nil {
		return apiUserErr(
			"Image generation failed.",
			"Check your API key, network connection, and model name.",
			fmt.Errorf("generate: %w", err),
		)
	}
	resp := result.response
	model = result.provider.Model
	req = result.request
	event.Provider = result.provider.ProviderName
	event.Model = model
	event.Outputs = len(resp.Data)

	if err := processAndOutput(cmd, outputContext{
		resp:  resp,
		model: model,
		params: map[string]any{
			"size":            req.Size,
			"quality":         req.Quality,
			"n":               req.N,
			"response_format": req.ResponseFormat,
		},
		latency: elapsed.Milliseconds(),
	}); err != nil {
		return imageError(err)
	}
	return nil
}

func validateReplicateDryRunModel(model string) error {
	owner, name, ok := strings.Cut(model, "/")
	if !ok || owner == "" || name == "" || strings.Contains(name, "/") {
		return configUserErr(
			"Replicate models must use owner/model format.",
			"Set a model such as 'black-forest-labs/flux-schnell'.",
			fmt.Errorf("replicate model must use owner/model format, got %q", model),
		)
	}
	return nil
}
