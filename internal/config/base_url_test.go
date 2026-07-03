package config

import "testing"

func TestNormalizeBaseURL_acceptsHTTPAndHTTPSSchemes(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want string
	}{
		{name: "https", raw: " https://api.example.com/v1/ ", want: "https://api.example.com/v1"},
		{name: "http", raw: "http://localhost:8080/", want: "http://localhost:8080"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NormalizeBaseURL(tt.raw)
			if err != nil {
				t.Fatalf("NormalizeBaseURL(%q): %v", tt.raw, err)
			}
			if got != tt.want {
				t.Fatalf("NormalizeBaseURL(%q) = %q, want %q", tt.raw, got, tt.want)
			}
		})
	}
}

func TestNormalizeBaseURL_rejectsInvalidURLs(t *testing.T) {
	tests := []string{"", "not-a-url", "ftp://api.example.com", "https://", "https:///v1"}
	for _, raw := range tests {
		t.Run(raw, func(t *testing.T) {
			if got, err := NormalizeBaseURL(raw); err == nil {
				t.Fatalf("NormalizeBaseURL(%q) = %q, want error", raw, got)
			}
		})
	}
}

func TestBaseURLIsInsecureHTTP(t *testing.T) {
	if !BaseURLIsInsecureHTTP("http://localhost:8080/v1") {
		t.Fatal("http base URL should be insecure")
	}
	if BaseURLIsInsecureHTTP("https://api.example.com/v1") {
		t.Fatal("https base URL should not be insecure")
	}
}
