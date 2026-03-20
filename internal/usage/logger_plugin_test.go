package usage

import (
	"context"
	"testing"
	"time"

	coreusage "github.com/router-for-me/CLIProxyAPI/v6/sdk/cliproxy/usage"
)

func TestRequestStatisticsGroupsByAuthIDAndRetainsProviderMeta(t *testing.T) {
	stats := NewRequestStatistics()

	record1 := coreusage.Record{
		Provider:     "claude",
		ProviderKey:  "claude",
		Model:        "claude-sonnet-4",
		APIKey:       "client-a",
		ClientAPIKey: "client-a",
		AuthID:       "auth-provider-a",
		AuthIndex:    "idx-a",
		AuthLabel:    "A 提供商",
		Source:       "A 提供商",
		RequestedAt:  time.Now(),
		Detail: coreusage.Detail{
			InputTokens:  10,
			OutputTokens: 5,
			TotalTokens:  15,
		},
	}
	record2 := record1
	record2.ClientAPIKey = "client-b"
	record2.APIKey = "client-b"
	record2.RequestedAt = record2.RequestedAt.Add(time.Second)

	stats.Record(context.Background(), record1)
	stats.Record(context.Background(), record2)

	snapshot := stats.Snapshot()
	apiSnapshot, ok := snapshot.APIs["auth-provider-a"]
	if !ok {
		t.Fatalf("expected stats keyed by auth id, got keys %#v", snapshot.APIs)
	}
	if apiSnapshot.AuthLabel != "A 提供商" {
		t.Fatalf("expected auth label to be preserved, got %q", apiSnapshot.AuthLabel)
	}
	if apiSnapshot.Provider != "claude" {
		t.Fatalf("expected provider to be preserved, got %q", apiSnapshot.Provider)
	}
	if apiSnapshot.ProviderKey != "claude" {
		t.Fatalf("expected provider_key to be preserved, got %q", apiSnapshot.ProviderKey)
	}
	if len(apiSnapshot.ClientAPIKeys) != 2 {
		t.Fatalf("expected two client api keys, got %#v", apiSnapshot.ClientAPIKeys)
	}

	modelSnapshot := apiSnapshot.Models["claude-sonnet-4"]
	if len(modelSnapshot.Details) != 2 {
		t.Fatalf("expected two request details, got %d", len(modelSnapshot.Details))
	}
	if modelSnapshot.Details[0].AuthID != "auth-provider-a" {
		t.Fatalf("expected request detail auth id, got %q", modelSnapshot.Details[0].AuthID)
	}
	if modelSnapshot.Details[0].AuthLabel != "A 提供商" {
		t.Fatalf("expected request detail auth label, got %q", modelSnapshot.Details[0].AuthLabel)
	}
}
