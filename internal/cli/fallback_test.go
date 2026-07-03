package cli

import "testing"

func TestSimilarModelIDRejectsDifferentScopedProviders(t *testing.T) {
	if similarModelID("vendor-a/foo", "vendor-b/foo") {
		t.Fatal("same leaf under different scoped providers should not match")
	}
}

func TestSimilarModelIDMatchesScopedAndUnscopedAlias(t *testing.T) {
	if !similarModelID("foo", "vendor/foo") {
		t.Fatal("scoped and unscoped aliases with the same leaf should match")
	}
}
