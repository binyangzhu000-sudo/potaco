package cli

import (
	"fmt"

	"github.com/ncxton/potaco/internal/config"
	"github.com/ncxton/potaco/internal/tui"
)

var (
	authAddIsInteractive = tui.IsInteractive
	authAddConfirmAction = tui.ConfirmAction
)

func confirmAuthAddBaseURLSafety(baseURL string) error {
	if !config.BaseURLIsInsecureHTTP(baseURL) {
		return nil
	}
	if !authAddIsInteractive() {
		return configUserErr(
			"Refusing unencrypted HTTP base URL.",
			"Run interactively and confirm you trust the URL, or use https://.",
			fmt.Errorf("insecure base URL: %s", baseURL),
		)
	}
	trusted, err := authAddConfirmAction(fmt.Sprintf(" Danger: %s uses unencrypted HTTP. Continue only if you trust this URL?", baseURL))
	if err != nil {
		return configError(err)
	}
	if !trusted {
		return configError(fmt.Errorf("cancelled by user"))
	}
	return nil
}
