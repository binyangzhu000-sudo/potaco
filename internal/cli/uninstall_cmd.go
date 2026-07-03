package cli

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/ncxton/potaco/internal/tui"
	"github.com/spf13/cobra"
)

var uninstallCmd = &cobra.Command{
	Use:   "uninstall",
	Short: "Remove the potaco binary and optionally its configuration",
	RunE:  runUninstall,
}

// findPotacoBinaryFn locates the running potaco binary path, resolving
// symlinks. It is a package-level variable so tests can override it with
// a fake path instead of resolving the test binary itself.
var findPotacoBinaryFn = findPotacoBinary
var confirmActionFn = tui.ConfirmAction

func init() {
	uninstallCmd.Flags().BoolP("yes", "y", false, "skip confirmation prompts")
	rootCmd.AddCommand(uninstallCmd)
}

func runUninstall(cmd *cobra.Command, args []string) error {
	yes, _ := cmd.Flags().GetBool("yes")
	nonInteractive := !tui.IsInteractive()

	// Locate the binary
	binaryPath, findErr := findPotacoBinaryFn()
	if findErr != nil && nonInteractive {
		renderWarningf(cmd.OutOrStdout(), "potaco binary not found: %v", findErr)
	}

	// Determine home directory
	home, err := os.UserHomeDir()
	if err != nil {
		return configUserErr(
			"Could not determine your home directory.",
			"",
			fmt.Errorf("user home dir: %w", err),
		)
	}
	configDir := filepath.Join(home, ".potaco")

	if nonInteractive {
		return runUninstallNonInteractive(cmd, binaryPath, configDir)
	}

	// Interactive mode: use the TUI flow
	return runUninstallInteractive(cmd, binaryPath, configDir, yes)
}

func runUninstallNonInteractive(cmd *cobra.Command, binaryPath, configDir string) error {
	out := cmd.OutOrStdout()

	if binaryPath != "" {
		if err := os.Remove(binaryPath); err != nil {
			if os.IsNotExist(err) {
				fmt.Fprintf(out, "Binary not found at %s (may have been removed already).\n", safeTerminalText(binaryPath))
			} else {
				return configUserErr(
					"Cannot remove the binary.",
					fmt.Sprintf("Check file permissions or remove manually: %s", binaryPath),
					fmt.Errorf("remove binary: %w", err),
				)
			}
		} else {
			fmt.Fprintf(out, "Binary removed: %s\n", safeTerminalText(binaryPath))
		}
	}

	renderSuccess(out, "Uninstall complete.")
	return nil
}

func runUninstallInteractive(cmd *cobra.Command, binaryPath, configDir string, yes bool) error {
	out := cmd.OutOrStdout()

	// Step 1: Confirm binary removal
	if !yes {
		confirmed, err := confirmActionFn(fmt.Sprintf("This will remove the potaco binary at '%s'. Continue?", binaryPath))
		if err != nil {
			renderError(out, "Cancelled.")
			return nil
		}
		if !confirmed {
			renderError(out, "Cancelled.")
			return nil
		}
	}

	// Step 2: Ask about config removal
	removeConfig := false
	if !yes {
		var err error
		removeConfig, err = confirmActionFn(fmt.Sprintf("Also remove configuration and credentials at '%s'?", configDir))
		if err != nil {
			renderError(out, "Cancelled.")
			return nil
		}
	}

	// Step 3: Final confirmation
	if !yes {
		summary := "Confirm: remove binary"
		if removeConfig {
			summary += " and config directory"
		}
		summary += "?"
		finalConfirm, err := confirmActionFn(summary)
		if err != nil {
			renderError(out, "Cancelled.")
			return nil
		}
		if !finalConfirm {
			renderError(out, "Cancelled.")
			return nil
		}
	}

	// Execute removal
	if binaryPath != "" {
		if err := os.Remove(binaryPath); err != nil {
			if os.IsNotExist(err) {
				fmt.Fprintf(out, "Binary not found at %s (may have been removed already).\n", safeTerminalText(binaryPath))
			} else {
				return configUserErr(
					"Cannot remove the binary.",
					fmt.Sprintf("Check file permissions or remove manually: %s", binaryPath),
					fmt.Errorf("remove binary: %w", err),
				)
			}
		} else {
			fmt.Fprintf(out, "Binary removed: %s\n", safeTerminalText(binaryPath))
		}
	}

	if removeConfig {
		if err := os.RemoveAll(configDir); err != nil {
			renderWarningf(out, "could not remove config directory: %v", err)
		} else {
			fmt.Fprintf(out, "Config directory removed: %s\n", safeTerminalText(configDir))
		}
	}

	renderSuccess(out, "Uninstall complete.")
	return nil
}

// findPotacoBinary locates the running potaco binary path, resolving
// symlinks. Falls back to searching PATH if os.Executable() fails.
func findPotacoBinary() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		path, lookupErr := exec.LookPath("potaco")
		if lookupErr != nil {
			return "", fmt.Errorf("could not locate potaco binary: %w", lookupErr)
		}
		return path, nil
	}
	resolved, err := filepath.EvalSymlinks(exe)
	if err != nil {
		return exe, nil
	}
	return resolved, nil
}
