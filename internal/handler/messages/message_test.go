package messages

import (
	"context"
	"fmt"
	"slices"
	"sync"
	"testing"

	"github.com/Tobias-Pe/discord-reply-bot/internal/models"
)

type stubStore struct {
	data map[models.MessageMatch][]string
}

func (s *stubStore) GetAllKeys(_ context.Context) ([]models.MessageMatch, error) {
	keys := make([]models.MessageMatch, 0, len(s.data))
	for k := range s.data {
		keys = append(keys, k)
	}
	return keys, nil
}

func (s *stubStore) GetAll(_ context.Context, key models.MessageMatch) ([]string, error) {
	return s.data[key], nil
}

func TestGetPossibleResponses(t *testing.T) {
	exactKey := models.MessageMatch{Message: "hello", IsExactMatch: true}
	occKey := models.MessageMatch{Message: "world", IsExactMatch: false}
	emptyKey := models.MessageMatch{Message: "", IsExactMatch: false}

	store := &stubStore{
		data: map[models.MessageMatch][]string{
			exactKey: {"Exact reply"},
			occKey:   {"Occurrence reply"},
			emptyKey: {"Should never match"},
		},
	}

	h := NewHandler(store, store, nil)
	keys := []models.MessageMatch{exactKey, occKey, emptyKey}

	if got := h.getPossibleResponses(context.Background(), keys, "hello"); !slices.Equal(got, []string{"Exact reply"}) {
		t.Errorf("exact match got %v, want [Exact reply]", got)
	}
	if got := h.getPossibleResponses(context.Background(), keys, "hello world!"); !slices.Equal(got, []string{"Occurrence reply"}) {
		t.Errorf("occurrence match got %v, want [Occurrence reply]", got)
	}
	if got := h.getPossibleResponses(context.Background(), keys, "unrelated"); len(got) != 0 {
		t.Errorf("unrelated input got %v, want empty", got)
	}
}

func TestLastMessagesBoundedAndConcurrent(t *testing.T) {
	h := NewHandler(nil, nil, nil)

	for i := range 15 {
		h.updateLastMessages(fmt.Sprintf("msg-%d", i))
	}

	got := h.GetLastMessages()
	if len(got) != messagesToKeepInLastMessages {
		t.Fatalf("len(GetLastMessages()) = %d, want %d", len(got), messagesToKeepInLastMessages)
	}
	if got[0] != "msg-5" || got[len(got)-1] != "msg-14" {
		t.Errorf("unexpected window: %v", got)
	}

	var wg sync.WaitGroup
	for i := range 10 {
		wg.Add(2)
		go func(id int) {
			defer wg.Done()
			for j := range 50 {
				h.updateLastMessages(fmt.Sprintf("g%d-%d", id, j))
			}
		}(i)
		go func() {
			defer wg.Done()
			for range 50 {
				_ = h.GetLastMessages()
			}
		}()
	}
	wg.Wait()
}
