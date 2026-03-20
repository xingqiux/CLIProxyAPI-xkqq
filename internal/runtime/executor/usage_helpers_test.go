package executor

import (
	"strings"
	"testing"

	cliproxyauth "github.com/router-for-me/CLIProxyAPI/v6/sdk/cliproxy/auth"
)

func TestResolveUsageSourcePrefersLabel(t *testing.T) {
	auth := &cliproxyauth.Auth{
		ID:       "auth-1",
		Provider: "claude",
		Label:    "A 提供商",
		Attributes: map[string]string{
			"api_key": "sk-secret-upstream",
		},
	}

	if got := resolveUsageSource(auth, "client-key"); got != "A 提供商" {
		t.Fatalf("expected label to be preferred, got %q", got)
	}
}

func TestResolveUsageSourceDoesNotLeakConfigAPIKey(t *testing.T) {
	auth := &cliproxyauth.Auth{
		ID:       "auth-2",
		Provider: "claude",
		Attributes: map[string]string{
			"api_key":      "sk-secret-upstream",
			"provider_key": "claude",
			"source":       "config:claude[test]",
		},
	}

	got := resolveUsageSource(auth, "")
	if got == "" {
		t.Fatal("expected non-empty source")
	}
	if got == "sk-secret-upstream" || strings.Contains(got, "sk-secret-upstream") {
		t.Fatalf("expected source to avoid leaking upstream api key, got %q", got)
	}
}

func TestResolveUsageSourceMasksClientAPIKeyFallback(t *testing.T) {
	raw := "sk-client-secret-123456"
	got := resolveUsageSource(nil, raw)
	if got == "" {
		t.Fatal("expected masked client key source")
	}
	if got == raw || strings.Contains(got, raw) {
		t.Fatalf("expected masked fallback source, got %q", got)
	}
}
