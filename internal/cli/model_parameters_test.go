package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/ncxton/potaco/internal/config"
	"github.com/spf13/cobra"
)

func TestWarnUnsupportedGenerateParametersForNonOpenAIProvider(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.Flags().String("quality", "", "")
	cmd.Flags().String("response-format", "", "")
	var buf bytes.Buffer
	cmd.SetErr(&buf)

	warnUnsupportedGenerateParameters(cmd, "replicate", config.ModelParameters{
		Quality:        "high",
		ResponseFormat: "url",
	})

	output := buf.String()
	for _, want := range []string{" Parameter quality", " Parameter response_format"} {
		if !strings.Contains(output, want) {
			t.Fatalf("warning output missing %q:\n%s", want, output)
		}
	}
}

func TestWarnUnsupportedGenerateParametersAllowsCustomProvider(t *testing.T) {
	cmd := &cobra.Command{}
	cmd.Flags().String("quality", "", "")
	cmd.Flags().String("response-format", "", "")
	var buf bytes.Buffer
	cmd.SetErr(&buf)

	warnUnsupportedGenerateParameters(cmd, "custom", config.ModelParameters{
		Quality:        "high",
		ResponseFormat: "url",
	})

	if buf.Len() != 0 {
		t.Fatalf("custom provider applies generation parameters, got warning:\n%s", buf.String())
	}
}

func TestWarnUnsupportedEditParametersForFalResponseFormat(t *testing.T) {
	cmd := &cobra.Command{}
	var buf bytes.Buffer
	cmd.SetErr(&buf)

	warnUnsupportedEditParameters(cmd, "fal", config.ModelParameters{
		ResponseFormat: "url",
	})

	if !strings.Contains(buf.String(), " Parameter response_format") {
		t.Fatalf("warning output missing response_format:\n%s", buf.String())
	}
}
