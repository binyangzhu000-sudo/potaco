package cli

import (
	"bytes"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/ncxton/potaco/internal/config"
	"github.com/ncxton/potaco/internal/tui"
	"github.com/spf13/cobra"
)

func resetAutoUpdateTest(t *testing.T) {
	t.Helper()
	resetRootCmdFlags(t)
	resetVersionCache()
	resetConfigSetFlags(t)
	resetUpdateCmdFlags(t)

	origVersion := Version
	origCheck := autoUpdateCheckLatest
	origInstall := autoUpdateInstall
	origPrompt := autoUpdatePrompt
	origInteractive := autoUpdateIsInteractive
	origNow := autoUpdateNow
	origTTL := autoUpdateCacheTTL

	Version = "v1.0.0"
	autoUpdateCheckLatest = checkLatestVersion
	autoUpdateInstall = installUpdate
	autoUpdatePrompt = promptAutoUpdate
	autoUpdateIsInteractive = tui.IsInteractive
	autoUpdateNow = time.Now
	autoUpdateCacheTTL = 24 * time.Hour

	t.Cleanup(func() {
		Version = origVersion
		autoUpdateCheckLatest = origCheck
		autoUpdateInstall = origInstall
		autoUpdatePrompt = origPrompt
		autoUpdateIsInteractive = origInteractive
		autoUpdateNow = origNow
		autoUpdateCacheTTL = origTTL
		resetRootCmdFlags(t)
		resetConfigSetFlags(t)
		resetUpdateCmdFlags(t)
	})
}

func seedAutoUpdateConfig(t *testing.T, home string, autoUpdate *bool) {
	t.Helper()
	cfg := &config.MultiProviderConfig{
		AutoUpdate:     autoUpdate,
		ActiveProvider: "openai",
		Providers: map[string]config.ProviderConfig{
			"openai": {Model: "gpt-image-2"},
		},
	}
	if err := config.SaveMultiProvider(filepath.Join(home, ".potaco", "config.yaml"), cfg); err != nil {
		t.Fatalf("seed config: %v", err)
	}
}

func runAutoUpdateRoot(t *testing.T, args ...string) (*bytes.Buffer, error) {
	t.Helper()
	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetErr(&buf)
	rootCmd.SetArgs(args)
	return &buf, rootCmd.Execute()
}

func TestAutoUpdateFreshCacheAvoidsNetwork(t *testing.T) {
	resetAutoUpdateTest(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	seedAutoUpdateConfig(t, home, nil)
	now := time.Date(2026, 6, 28, 12, 0, 0, 0, time.UTC)
	autoUpdateNow = func() time.Time { return now }
	if err := config.SaveUpdateCache(config.DefaultUpdateCachePath(), &config.UpdateCache{
		LastUpdateCheck: now.Add(-time.Hour),
		LatestVersion:   "v1.0.0",
	}); err != nil {
		t.Fatalf("seed update cache: %v", err)
	}

	autoUpdateIsInteractive = func() bool { return true }
	autoUpdateCheckLatest = func() (string, error) {
		t.Fatal("fresh cache should not call latest-version network check")
		return "", nil
	}

	if _, err := runAutoUpdateRoot(t, "config", "show"); err != nil {
		t.Fatalf("Execute: %v", err)
	}
}

func TestAutoUpdateStaleCacheChecksLatestAndWritesCache(t *testing.T) {
	resetAutoUpdateTest(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	seedAutoUpdateConfig(t, home, nil)
	now := time.Date(2026, 6, 28, 12, 0, 0, 0, time.UTC)
	autoUpdateNow = func() time.Time { return now }
	if err := config.SaveUpdateCache(config.DefaultUpdateCachePath(), &config.UpdateCache{
		LastUpdateCheck: now.Add(-48 * time.Hour),
		LatestVersion:   "v1.0.0",
	}); err != nil {
		t.Fatalf("seed update cache: %v", err)
	}

	calls := 0
	autoUpdateIsInteractive = func() bool { return true }
	autoUpdateCheckLatest = func() (string, error) {
		calls++
		return "v1.0.0", nil
	}

	if _, err := runAutoUpdateRoot(t, "config", "show"); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if calls != 1 {
		t.Fatalf("latest check calls = %d, want 1", calls)
	}
	cache, err := config.LoadUpdateCache(config.DefaultUpdateCachePath())
	if err != nil {
		t.Fatalf("LoadUpdateCache: %v", err)
	}
	if !cache.LastUpdateCheck.Equal(now) || cache.LatestVersion != "v1.0.0" {
		t.Fatalf("cache = %+v, want refreshed at %v with v1.0.0", cache, now)
	}
}

func TestAutoUpdateDismissedVersionSuppressesPrompt(t *testing.T) {
	resetAutoUpdateTest(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	seedAutoUpdateConfig(t, home, nil)
	now := time.Date(2026, 6, 28, 12, 0, 0, 0, time.UTC)
	autoUpdateNow = func() time.Time { return now }
	if err := config.SaveUpdateCache(config.DefaultUpdateCachePath(), &config.UpdateCache{
		LastUpdateCheck:  now.Add(-time.Hour),
		LatestVersion:    "v1.1.0",
		DismissedVersion: "v1.1.0",
	}); err != nil {
		t.Fatalf("seed update cache: %v", err)
	}

	autoUpdateIsInteractive = func() bool { return true }
	autoUpdatePrompt = func(string) (bool, error) {
		t.Fatal("dismissed version should not prompt")
		return false, nil
	}

	if _, err := runAutoUpdateRoot(t, "config", "show"); err != nil {
		t.Fatalf("Execute: %v", err)
	}
}

func TestAutoUpdateNoStoresDismissedVersion(t *testing.T) {
	resetAutoUpdateTest(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	seedAutoUpdateConfig(t, home, nil)
	now := time.Date(2026, 6, 28, 12, 0, 0, 0, time.UTC)
	autoUpdateNow = func() time.Time { return now }

	autoUpdateIsInteractive = func() bool { return true }
	autoUpdateCheckLatest = func() (string, error) { return "v1.1.0", nil }
	autoUpdatePrompt = func(string) (bool, error) { return false, nil }
	autoUpdateInstall = func(*cobra.Command, string) error {
		t.Fatal("declined update should not run installer")
		return nil
	}

	if _, err := runAutoUpdateRoot(t, "config", "show"); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	cache, err := config.LoadUpdateCache(config.DefaultUpdateCachePath())
	if err != nil {
		t.Fatalf("LoadUpdateCache: %v", err)
	}
	if cache.DismissedVersion != "v1.1.0" {
		t.Fatalf("DismissedVersion = %q, want v1.1.0", cache.DismissedVersion)
	}
}

func TestAutoUpdateInstallerFailureReturnsError(t *testing.T) {
	resetAutoUpdateTest(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	seedAutoUpdateConfig(t, home, nil)

	autoUpdateIsInteractive = func() bool { return true }
	autoUpdateCheckLatest = func() (string, error) { return "v1.1.0", nil }
	autoUpdatePrompt = func(string) (bool, error) { return true, nil }
	autoUpdateInstall = func(*cobra.Command, string) error { return errors.New("installer failed") }

	_, err := runAutoUpdateRoot(t, "config", "show")
	if err == nil {
		t.Fatal("accepted update should return installer failure")
	}
}

func TestAutoUpdateSkips(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		prep func()
	}{
		{name: "unknown version", args: []string{"config", "show"}, prep: func() { Version = "unknown" }},
		{name: "non interactive flag", args: []string{"--non-interactive", "config", "show"}, prep: func() { autoUpdateIsInteractive = tui.IsInteractive }},
		{name: "json", args: []string{"--json", "config", "show"}},
		{name: "json after subcommand", args: []string{"config", "show", "--json"}},
		{name: "disable auto update", args: []string{"config", "set", "auto_update", "false"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resetAutoUpdateTest(t)
			home := t.TempDir()
			t.Setenv("HOME", home)
			seedAutoUpdateConfig(t, home, nil)
			autoUpdateIsInteractive = func() bool { return true }
			autoUpdateCheckLatest = func() (string, error) {
				t.Fatal("skip path should not check latest version")
				return "", nil
			}
			if tc.prep != nil {
				tc.prep()
			}

			_, _ = runAutoUpdateRoot(t, tc.args...)
		})
	}
}

func TestAutoUpdateDisabledInConfigSkips(t *testing.T) {
	resetAutoUpdateTest(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	disabled := false
	seedAutoUpdateConfig(t, home, &disabled)
	autoUpdateIsInteractive = func() bool { return true }
	autoUpdateCheckLatest = func() (string, error) {
		t.Fatal("auto_update false should skip latest version check")
		return "", nil
	}

	if _, err := runAutoUpdateRoot(t, "config", "show"); err != nil {
		t.Fatalf("Execute: %v", err)
	}
}
