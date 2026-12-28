package cache

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/Tobias-Pe/discord-reply-bot/internal/models"
)

type stubFetcher struct {
	calls atomic.Int32
	keys  []models.MessageMatch
}

func (f *stubFetcher) GetAllKeys(_ context.Context) ([]models.MessageMatch, error) {
	f.calls.Add(1)
	return f.keys, nil
}

func TestKeyCacheCachesAndInvalidates(t *testing.T) {
	fetcher := &stubFetcher{
		keys: []models.MessageMatch{{Message: "hello", IsExactMatch: true}},
	}
	c := NewKeyCache(fetcher, nil)
	ctx := context.Background()

	keys, err := c.GetAllKeys(ctx)
	if err != nil || len(keys) != 1 {
		t.Fatalf("GetAllKeys() = %v, %v", keys, err)
	}
	// Mutating returned slice must not corrupt cached copy.
	keys[0].Message = "mutated"

	keys2, err := c.GetAllKeys(ctx)
	if err != nil || keys2[0].Message != "hello" {
		t.Fatalf("cached slice was mutated: %v", keys2)
	}
	if fetcher.calls.Load() != 1 {
		t.Fatalf("expected 1 fetch call, got %d", fetcher.calls.Load())
	}

	c.Invalidate()
	if _, err := c.GetAllKeys(ctx); err != nil {
		t.Fatalf("GetAllKeys() after invalidate error = %v", err)
	}
	if fetcher.calls.Load() != 2 {
		t.Fatalf("expected 2 fetch calls after invalidate, got %d", fetcher.calls.Load())
	}
}

func TestKeyCacheConcurrentAccess(t *testing.T) {
	fetcher := &stubFetcher{
		keys: []models.MessageMatch{{Message: "ping", IsExactMatch: false}},
	}
	c := NewKeyCache(fetcher, nil)
	ctx := context.Background()

	var wg sync.WaitGroup
	for range 20 {
		wg.Add(2)
		go func() {
			defer wg.Done()
			for range 50 {
				if _, err := c.GetAllKeys(ctx); err != nil {
					t.Errorf("GetAllKeys() error = %v", err)
				}
			}
		}()
		go func() {
			defer wg.Done()
			for range 50 {
				c.Invalidate()
			}
		}()
	}
	wg.Wait()
}
