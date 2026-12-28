package storage

import (
	"context"
	"slices"
	"testing"

	"github.com/Tobias-Pe/discord-reply-bot/internal/models"
	"github.com/alicebob/miniredis/v2"
)

func newTestClient(t *testing.T) (*miniredis.Miniredis, *Client) {
	t.Helper()
	server := miniredis.RunT(t)
	client, err := NewClient(server.Addr(), nil)
	if err != nil {
		t.Fatalf("NewClient() unexpected error: %v", err)
	}
	t.Cleanup(func() {
		_ = client.Close()
	})
	return server, client
}

func TestNewClientAndConnection(t *testing.T) {
	server := miniredis.RunT(t)
	ctx := context.Background()

	tests := []struct {
		name        string
		redisURL    string
		wantInitErr bool
		wantPingErr bool
	}{
		{name: "Host port address", redisURL: server.Addr(), wantInitErr: false, wantPingErr: false},
		{name: "Redis URL format", redisURL: "redis://" + server.Addr() + "/0", wantInitErr: false, wantPingErr: false},
		{name: "Invalid Redis URL", redisURL: "redis://:bad%zz@localhost:6379", wantInitErr: true},
		{name: "Unreachable address", redisURL: "127.0.0.1:1", wantInitErr: false, wantPingErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, err := NewClient(tt.redisURL, nil)
			if (err != nil) != tt.wantInitErr {
				t.Fatalf("NewClient() error = %v, wantInitErr %v", err, tt.wantInitErr)
			}
			if err != nil {
				return
			}
			defer func() { _ = client.Close() }()

			if err := client.CheckConnection(ctx); (err != nil) != tt.wantPingErr {
				t.Errorf("CheckConnection() error = %v, wantPingErr %v", err, tt.wantPingErr)
			}
		})
	}
}

func TestAddGetRemoveRename(t *testing.T) {
	_, client := newTestClient(t)
	ctx := context.Background()

	key := models.MessageMatch{Message: "hello", IsExactMatch: false}
	if err := client.AddElement(ctx, key, "Hi there"); err != nil {
		t.Fatalf("AddElement() error = %v", err)
	}
	if err := client.AddElement(ctx, key, "Hey!"); err != nil {
		t.Fatalf("AddElement() error = %v", err)
	}

	got, err := client.GetAll(ctx, key)
	if err != nil {
		t.Fatalf("GetAll() error = %v", err)
	}
	slices.Sort(got)
	want := []string{"Hey!", "Hi there"}
	if !slices.Equal(got, want) {
		t.Fatalf("GetAll() = %v, want %v", got, want)
	}

	newKey := models.MessageMatch{Message: "greetings", IsExactMatch: false}
	if err := client.RenameKey(ctx, key, newKey); err != nil {
		t.Fatalf("RenameKey() error = %v", err)
	}

	if err := client.RemoveElement(ctx, newKey, "Hey!"); err != nil {
		t.Fatalf("RemoveElement() error = %v", err)
	}
	got, err = client.GetAll(ctx, newKey)
	if err != nil {
		t.Fatalf("GetAll() after remove error = %v", err)
	}
	if !slices.Equal(got, []string{"Hi there"}) {
		t.Fatalf("GetAll() after remove = %v, want [Hi there]", got)
	}

	if err := client.RemoveKey(ctx, newKey); err != nil {
		t.Fatalf("RemoveKey() error = %v", err)
	}
	got, err = client.GetAll(ctx, newKey)
	if err != nil {
		t.Fatalf("GetAll() after RemoveKey error = %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("expected empty replies after RemoveKey, got %v", got)
	}
}

func TestGetAllKeysSkipsInvalidKeys(t *testing.T) {
	server, client := newTestClient(t)
	ctx := context.Background()

	key1 := models.MessageMatch{Message: "a", IsExactMatch: false}
	key2 := models.MessageMatch{Message: "a", IsExactMatch: true}
	if err := client.AddElement(ctx, key1, "b"); err != nil {
		t.Fatalf("AddElement() error = %v", err)
	}
	if err := client.AddElement(ctx, key2, "b"); err != nil {
		t.Fatalf("AddElement() error = %v", err)
	}
	// Insert an unrelated non-JSON key into Redis DB 0.
	if err := server.Set("unrelated-key", "value"); err != nil {
		t.Fatalf("miniredis Set() error = %v", err)
	}

	got, err := client.GetAllKeys(ctx)
	if err != nil {
		t.Fatalf("GetAllKeys() error = %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("GetAllKeys() returned %d keys (%v), want 2", len(got), got)
	}
	if !slices.Contains(got, key1) || !slices.Contains(got, key2) {
		t.Errorf("GetAllKeys() = %v, missing expected keys", got)
	}
}
