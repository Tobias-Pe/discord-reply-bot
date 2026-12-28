package commands

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/Tobias-Pe/discord-reply-bot/internal/models"
	"github.com/bwmarrin/discordgo"
)

type stubStore struct {
	replies map[models.MessageMatch][]string
}

func (s *stubStore) CheckConnection(context.Context) error { return nil }
func (s *stubStore) AddElement(_ context.Context, key models.MessageMatch, value string) error {
	s.replies[key] = append(s.replies[key], value)
	return nil
}
func (s *stubStore) RenameKey(_ context.Context, key, newKey models.MessageMatch) error {
	s.replies[newKey] = s.replies[key]
	delete(s.replies, key)
	return nil
}
func (s *stubStore) RemoveElement(context.Context, models.MessageMatch, string) error { return nil }
func (s *stubStore) RemoveKey(_ context.Context, key models.MessageMatch) error {
	delete(s.replies, key)
	return nil
}
func (s *stubStore) GetAll(_ context.Context, key models.MessageMatch) ([]string, error) {
	return s.replies[key], nil
}
func (s *stubStore) GetAllKeys(context.Context) ([]models.MessageMatch, error) {
	keys := make([]models.MessageMatch, 0, len(s.replies))
	for k := range s.replies {
		keys = append(keys, k)
	}
	return keys, nil
}
func (s *stubStore) Close() error { return nil }

type stubCache struct {
	keys []models.MessageMatch
}

func (c *stubCache) GetAllKeys(context.Context) ([]models.MessageMatch, error) { return c.keys, nil }
func (c *stubCache) Invalidate()                                               {}

func TestTransformSelectedChoicesLimitsAndDeduplicates(t *testing.T) {
	input := make([]string, 0, 35)
	input = append(input, "", strings.Repeat("a", MaxChoiceLength+1), "dup", "dup")
	for i := range 30 {
		input = append(input, fmt.Sprintf("choice-%02d", i))
	}

	got := TransformSelectedChoices(input)
	if len(got) != MaxAutocompleteChoices {
		t.Fatalf("len(TransformSelectedChoices) = %d, want %d", len(got), MaxAutocompleteChoices)
	}
	if got[0].Value != "dup" || got[1].Value != "choice-00" {
		t.Errorf("unexpected choices prefix: %v, %v", got[0].Value, got[1].Value)
	}
}

func TestSearchChoicesCaseInsensitive(t *testing.T) {
	all := []string{"Hello World", "goodbye", strings.Repeat("x", MaxChoiceLength+5)}
	got := SearchChoices("HELLO", all)
	if len(got) != 1 || got[0] != "Hello World" {
		t.Errorf("SearchChoices() = %v, want [Hello World]", got)
	}
}

func TestBuildReplyChoicesPreservesCase(t *testing.T) {
	key := models.MessageMatch{Message: "hi", IsExactMatch: true}
	store := &stubStore{
		replies: map[models.MessageMatch][]string{
			key: {"Hello There!"},
		},
	}
	deps := Dependencies{
		Store:    store,
		KeyCache: &stubCache{keys: []models.MessageMatch{key}},
	}
	options := map[string]*discordgo.ApplicationCommandInteractionDataOption{
		MatchTypeOptionName:   {Name: MatchTypeOptionName, Type: discordgo.ApplicationCommandOptionString, Value: models.MatchTypeExact},
		ToBeMatchedOptionName: {Name: ToBeMatchedOptionName, Type: discordgo.ApplicationCommandOptionString, Value: "HI"},
	}

	choices := buildReplyChoices(context.Background(), deps, "Hello", options)
	if len(choices) != 2 {
		t.Fatalf("expected 2 choices, got %d: %+v", len(choices), choices)
	}
	if choices[0].Value != "Hello" {
		t.Errorf("typed reply choice was lowercased: got %q, want %q", choices[0].Value, "Hello")
	}
	if choices[1].Value != "Hello There!" {
		t.Errorf("stored reply choice mismatch: got %q, want %q", choices[1].Value, "Hello There!")
	}
}

func TestAllCommandsUseStaticMatchTypeChoices(t *testing.T) {
	cmds := All(Dependencies{})
	if len(cmds) != 6 {
		t.Fatalf("expected 6 commands, got %d", len(cmds))
	}
	for _, cmd := range cmds {
		foundMatchType := false
		for _, opt := range cmd.Cmd.Options {
			if opt.Name == MatchTypeOptionName {
				foundMatchType = true
				if opt.Autocomplete {
					t.Errorf("command %q match-type option should use static Choices instead of Autocomplete", cmd.Cmd.Name)
				}
				if len(opt.Choices) != len(models.AllMatchChoices) {
					t.Errorf("command %q match-type option has %d choices, want %d", cmd.Cmd.Name, len(opt.Choices), len(models.AllMatchChoices))
				}
			}
		}
		if !foundMatchType {
			t.Errorf("command %q missing match-type option", cmd.Cmd.Name)
		}
	}
}
