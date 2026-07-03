package cli

import "github.com/ncxton/potaco/internal/config"

func validateCommandBaseURL(baseURL string) (string, error) {
	return validateBaseURL(baseURL)
}

func validateDiscoveryBaseURL(baseURL string) (string, error) {
	return validateBaseURL(baseURL)
}

func validateRuntimeBaseURL(baseURL string) (string, error) {
	return validateBaseURL(baseURL)
}

func validateBaseURL(baseURL string) (string, error) {
	if baseURL == "" {
		return "", nil
	}
	normalized, err := config.NormalizeBaseURL(baseURL)
	if err != nil {
		return "", configUserErr("Invalid base URL.", "Use a full http:// or https:// URL.", err)
	}
	if err := confirmAuthAddBaseURLSafety(normalized); err != nil {
		return "", err
	}
	return normalized, nil
}
