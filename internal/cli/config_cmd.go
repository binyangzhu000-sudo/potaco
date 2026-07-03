package cli

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/ncxton/potaco/internal/config"
	"github.com/spf13/cobra"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage provider configuration",
}

var configSetCmd = &cobra.Command{
	Use:   "set <key> <value>",
	Short: "Set configuration values for the active provider",
	RunE:  runConfigSet,
}

var configShowCmd = &cobra.Command{
	Use:   "show",
	Short: "Show current configuration",
	RunE:  runConfigShow,
}

func init() {
	configSetCmd.Flags().String("model", "", "model for the active provider")
	configSetCmd.Flags().String("base-url", "", "base URL for the active provider")
	configSetCmd.Flags().Int("retries", 0, "max retry attempts for the active provider")
	configSetCmd.Flags().String("timeout", "", "request timeout in seconds for the active provider (e.g., 120)")
	_ = configSetCmd.Flags().MarkHidden("model")
	_ = configSetCmd.Flags().MarkHidden("base-url")
	_ = configSetCmd.Flags().MarkHidden("retries")
	_ = configSetCmd.Flags().MarkHidden("timeout")

	configCmd.AddCommand(configSetCmd)
	configCmd.AddCommand(configShowCmd)
	rootCmd.AddCommand(configCmd)
}

func runConfigSet(cmd *cobra.Command, args []string) error {
	path := config.DefaultConfigPath()

	cfg, err := config.LoadMultiProvider(path)
	if err != nil {
		return configError(err)
	}

	if len(args) > 0 {
		if len(args) != 2 {
			return configError(fmt.Errorf("usage: potaco config set <key> <value>"))
		}
		if err := setConfigKeyValue(cfg, args[0], args[1]); err != nil {
			return configError(err)
		}
		if err := config.SaveMultiProvider(path, cfg); err != nil {
			return configError(err)
		}
		renderSuccessf(cmd.OutOrStdout(), "Configuration saved to %s.", path)
		return nil
	}

	if cfg.ActiveProvider == "" {
		return configError(fmt.Errorf("no active provider. Use 'potaco auth add <provider>' to connect one"))
	}

	pc, ok := cfg.Providers[cfg.ActiveProvider]
	if !ok {
		return configError(fmt.Errorf("active provider %q has no config entry. Use 'potaco auth add %s' first", cfg.ActiveProvider, cfg.ActiveProvider))
	}

	changed := false
	if cmd.Flags().Changed("model") {
		model, _ := cmd.Flags().GetString("model")
		pc.Model = model
		cfg.ActiveModel = model
		changed = true
	}
	if cmd.Flags().Changed("base-url") {
		baseURL, _ := cmd.Flags().GetString("base-url")
		normalized, err := validateCommandBaseURL(baseURL)
		if err != nil {
			return err
		}
		pc.BaseURL = normalized
		changed = true
	}
	if cmd.Flags().Changed("retries") {
		retries, _ := cmd.Flags().GetInt("retries")
		pc.Retries = retries
		changed = true
	}
	if cmd.Flags().Changed("timeout") {
		timeoutStr, _ := cmd.Flags().GetString("timeout")
		timeout, err := parseTimeoutString(timeoutStr)
		if err != nil {
			return configError(err)
		}
		pc.Timeout = int(timeout.Seconds())
		changed = true
	}

	if !changed {
		return configError(fmt.Errorf("no value specified. Use 'potaco config set <key> <value>'"))
	}

	cfg.Providers[cfg.ActiveProvider] = pc

	if err := config.SaveMultiProvider(path, cfg); err != nil {
		return configError(err)
	}

	renderSuccessf(cmd.OutOrStdout(), "Configuration saved to %s.", path)
	return nil
}

func setConfigKeyValue(cfg *config.MultiProviderConfig, key, value string) error {
	if key == "auto_update" {
		v, err := strconv.ParseBool(value)
		if err != nil {
			return fmt.Errorf("auto_update must be true or false, got %q", value)
		}
		cfg.AutoUpdate = &v
		return nil
	}

	if strings.HasPrefix(key, "providers.") {
		parts := strings.Split(key, ".")
		if len(parts) == 3 && parts[1] != "" {
			return setProviderConfigValue(cfg, parts[1], parts[2], value)
		}
		if len(parts) >= 6 && parts[1] != "" && parts[2] == "models" && parts[len(parts)-2] == "parameters" {
			modelID := strings.Join(parts[3:len(parts)-2], ".")
			if modelID == "" {
				return fmt.Errorf("unknown config key %q", key)
			}
			return setProviderModelParameterValue(cfg, parts[1], modelID, parts[len(parts)-1], value)
		}
		if len(parts) >= 5 && parts[1] != "" && parts[2] == "models" && parts[len(parts)-1] == "edit" {
			modelID := strings.Join(parts[3:len(parts)-1], ".")
			if modelID == "" {
				return fmt.Errorf("unknown config key %q", key)
			}
			return setProviderModelEditValue(cfg, parts[1], modelID, value)
		}
		if len(parts) != 3 || parts[1] == "" {
			return fmt.Errorf("unknown config key %q", key)
		}
	}

	switch key {
	case "model", "base_url", "retries", "timeout":
		if cfg.ActiveProvider == "" {
			return fmt.Errorf("no active provider. Use 'potaco auth add <provider>' to connect one")
		}
		return setProviderConfigValue(cfg, cfg.ActiveProvider, key, value)
	case "model.edit":
		if cfg.ActiveProvider == "" {
			return fmt.Errorf("no active provider. Use 'potaco auth add <provider>' to connect one")
		}
		pc := cfg.Providers[cfg.ActiveProvider]
		if pc.Model == "" {
			return fmt.Errorf("active provider %q has no model configured", cfg.ActiveProvider)
		}
		return setProviderModelEditValue(cfg, cfg.ActiveProvider, pc.Model, value)
	default:
		if strings.HasPrefix(key, "model.parameters.") {
			if cfg.ActiveProvider == "" {
				return fmt.Errorf("no active provider. Use 'potaco auth add <provider>' to connect one")
			}
			pc := cfg.Providers[cfg.ActiveProvider]
			if pc.Model == "" {
				return fmt.Errorf("active provider %q has no model configured", cfg.ActiveProvider)
			}
			field := strings.TrimPrefix(key, "model.parameters.")
			return setProviderModelParameterValue(cfg, cfg.ActiveProvider, pc.Model, field, value)
		}
		return fmt.Errorf("unknown config key %q", key)
	}
}

func setProviderConfigValue(cfg *config.MultiProviderConfig, providerName, field, value string) error {
	if cfg.Providers == nil {
		cfg.Providers = make(map[string]config.ProviderConfig)
	}
	pc, ok := cfg.Providers[providerName]
	if !ok {
		return fmt.Errorf("provider %q is not configured. Use 'potaco auth add %s' first", providerName, providerName)
	}
	switch field {
	case "model":
		pc.Model = value
		if providerName == cfg.ActiveProvider {
			cfg.ActiveModel = value
		}
	case "base_url":
		normalized, err := validateCommandBaseURL(value)
		if err != nil {
			return err
		}
		pc.BaseURL = normalized
	case "retries":
		retries, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("retries must be a number, got %q", value)
		}
		pc.Retries = retries
	case "timeout":
		timeout, err := parseTimeoutString(value)
		if err != nil {
			return err
		}
		pc.Timeout = int(timeout.Seconds())
	default:
		return fmt.Errorf("unknown config key %q", "providers."+providerName+"."+field)
	}
	cfg.Providers[providerName] = pc
	return nil
}

func setProviderModelEditValue(cfg *config.MultiProviderConfig, providerName, modelID, value string) error {
	edit, err := strconv.ParseBool(value)
	if err != nil {
		return fmt.Errorf("model edit must be true or false, got %q", value)
	}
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
	mc.Edit = edit
	pc.Models[modelID] = mc
	cfg.Providers[providerName] = pc
	return nil
}

func runConfigShow(cmd *cobra.Command, args []string) error {
	path := config.DefaultConfigPath()

	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			// Keep this as normal command output: no config file is an empty state,
			// not a failed command.
			fmt.Fprintln(cmd.OutOrStdout(), "No configuration found. Use 'potaco auth add <provider>' to connect.")
			return nil
		}
		return configError(fmt.Errorf("read config: %w", err))
	}
	if len(raw) == 0 {
		fmt.Fprintln(cmd.OutOrStdout(), "No configuration found. Use 'potaco auth add <provider>' to connect.")
		return nil
	}
	fmt.Fprint(cmd.OutOrStdout(), string(raw))
	return nil
}
