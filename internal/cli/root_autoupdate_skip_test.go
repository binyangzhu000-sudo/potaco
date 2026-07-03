package cli

import (
	"testing"

	"github.com/spf13/cobra"
)

func TestAutoUpdateSkipsCommandPaths(t *testing.T) {
	for _, cmd := range []*cobra.Command{
		updateCmd,
		versionCmd,
		uninstallCmd,
		{Use: "help"},
		findRootSubcommand(t, "completion"),
	} {
		t.Run(cmd.Name(), func(t *testing.T) {
			resetAutoUpdateTest(t)
			autoUpdateIsInteractive = func() bool { return true }
			if !shouldSkipAutoUpdate(cmd) {
				t.Fatalf("%s path should skip auto-update", cmd.Name())
			}
		})
	}
}

func findRootSubcommand(t *testing.T, name string) *cobra.Command {
	t.Helper()
	for _, cmd := range rootCmd.Commands() {
		if cmd.Name() == name {
			return cmd
		}
	}
	t.Fatalf("root command %q not found", name)
	return nil
}
