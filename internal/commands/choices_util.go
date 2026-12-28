package commands

import (
	"context"
	"slices"
	"strings"

	"github.com/Tobias-Pe/discord-reply-bot/internal/models"
	"github.com/bwmarrin/discordgo"
)

const (
	MaxChoiceLength        = 100
	MaxAutocompleteChoices = 25
)

func TransformSelectedChoices(selectedMatchChoices []string) []*discordgo.ApplicationCommandOptionChoice {
	var choices []*discordgo.ApplicationCommandOptionChoice
	seen := make(map[string]struct{}, len(selectedMatchChoices))

	for _, selectedMatchChoice := range selectedMatchChoices {
		if len(choices) >= MaxAutocompleteChoices {
			break
		}
		if selectedMatchChoice == "" || len(selectedMatchChoice) > MaxChoiceLength {
			continue
		}
		if _, exists := seen[selectedMatchChoice]; exists {
			continue
		}
		seen[selectedMatchChoice] = struct{}{}
		choices = append(choices, &discordgo.ApplicationCommandOptionChoice{
			Name:  selectedMatchChoice,
			Value: selectedMatchChoice,
		})
	}
	return choices
}

func SearchChoices(searchInput string, allChoices []string) []string {
	needle := strings.ToLower(searchInput)
	var selectedChoices []string
	for _, matchChoice := range allChoices {
		if matchChoice == "" || len(matchChoice) > MaxChoiceLength {
			continue
		}
		if needle == "" || strings.Contains(strings.ToLower(matchChoice), needle) {
			selectedChoices = append(selectedChoices, matchChoice)
		}
	}
	return selectedChoices
}

func buildAutocompleteChoices(focusedInput string, normalizeTyped bool, candidates []string) []*discordgo.ApplicationCommandOptionChoice {
	var choices []*discordgo.ApplicationCommandOptionChoice
	seen := make(map[string]struct{})

	if focusedInput != "" && len(focusedInput) <= MaxChoiceLength {
		value := focusedInput
		if normalizeTyped {
			value = models.NormalizeMessage(focusedInput)
		}
		if value != "" {
			seen[value] = struct{}{}
			choices = append(choices, &discordgo.ApplicationCommandOptionChoice{
				Name:  focusedInput,
				Value: value,
			})
		}
	}

	matched := SearchChoices(focusedInput, candidates)
	for _, item := range matched {
		if len(choices) >= MaxAutocompleteChoices {
			break
		}
		if _, exists := seen[item]; exists {
			continue
		}
		seen[item] = struct{}{}
		choices = append(choices, &discordgo.ApplicationCommandOptionChoice{
			Name:  item,
			Value: item,
		})
	}

	return choices
}

func buildKeyChoices(ctx context.Context, deps Dependencies, focusedInput string, options map[string]*discordgo.ApplicationCommandInteractionDataOption, requireMatchType bool) []*discordgo.ApplicationCommandOptionChoice {
	matchType, hasMatchType := optionString(options, MatchTypeOptionName)
	if requireMatchType && !hasMatchType {
		deps.Logger.Debugw("Couldn't fetch value of option match-type", "options", options)
		return buildAutocompleteChoices(focusedInput, true, nil)
	}

	messageMatches, err := deps.KeyCache.GetAllKeys(ctx)
	if err != nil {
		deps.Logger.Debugw("Couldn't fetch all messageMatches", "error", err)
		return buildAutocompleteChoices(focusedInput, true, nil)
	}

	var keys []string
	if hasMatchType {
		isExactMatch := models.IsExactMatchChoice(matchType)
		for _, match := range messageMatches {
			if match.IsExactMatch == isExactMatch {
				keys = append(keys, match.Message)
			}
		}
	} else {
		seen := make(map[string]struct{}, len(messageMatches))
		for _, match := range messageMatches {
			if _, exists := seen[match.Message]; !exists {
				seen[match.Message] = struct{}{}
				keys = append(keys, match.Message)
			}
		}
	}

	slices.Sort(keys)
	return buildAutocompleteChoices(focusedInput, true, keys)
}

func buildReplyChoices(ctx context.Context, deps Dependencies, focusedInput string, options map[string]*discordgo.ApplicationCommandInteractionDataOption) []*discordgo.ApplicationCommandOptionChoice {
	matchType, hasMatchType := optionString(options, MatchTypeOptionName)
	toBeMatched, hasToBeMatched := optionString(options, ToBeMatchedOptionName)
	if !hasMatchType || !hasToBeMatched {
		deps.Logger.Debugw("Couldn't fetch value of option match-type and/or to-be-matched", "options", options)
		return buildAutocompleteChoices(focusedInput, false, nil)
	}

	key := models.MessageMatch{
		Message:      models.NormalizeMessage(toBeMatched),
		IsExactMatch: models.IsExactMatchChoice(matchType),
	}
	values, err := deps.Store.GetAll(ctx, key)
	if err != nil {
		deps.Logger.Debugw("Couldn't get key's values", "key", key, "error", err)
		return buildAutocompleteChoices(focusedInput, false, nil)
	}

	slices.Sort(values)
	return buildAutocompleteChoices(focusedInput, false, values)
}
