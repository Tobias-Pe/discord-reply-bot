package commands

import (
	"context"
	"fmt"

	"github.com/Tobias-Pe/discord-reply-bot/internal/models"
	"github.com/bwmarrin/discordgo"
)

func newEditReplyCommand(deps Dependencies) Command {
	cmd := &discordgo.ApplicationCommand{
		Name:        "edit-reply",
		Description: "Edit a reply to a strict or not so strict matched message",
		Type:        discordgo.ChatApplicationCommand,
		Options: []*discordgo.ApplicationCommandOption{
			matchTypeOption("Which type of message you want to edit.", true),
			{
				Type:         discordgo.ApplicationCommandOptionString,
				Name:         ToBeMatchedOptionName,
				Description:  "Which match you want to edit.",
				Required:     true,
				Autocomplete: true,
			},
			{
				Type:         discordgo.ApplicationCommandOptionString,
				Name:         ToBeAnsweredOptionName,
				Description:  "Which answer you want to edit.",
				Required:     true,
				Autocomplete: true,
			},
			{
				Type:        discordgo.ApplicationCommandOptionString,
				Name:        NewToBeAnsweredOptionName,
				Description: "What do you want as an answer instead?",
				Required:    true,
			},
		},
	}

	return Command{
		Cmd: cmd,
		Callback: func(s *discordgo.Session, i *discordgo.InteractionCreate) {
			switch i.Type {
			case discordgo.InteractionApplicationCommand:
				executeEditReply(s, i, deps)
			case discordgo.InteractionApplicationCommandAutocomplete:
				autocompleteEditReply(s, i, deps)
			}
		},
	}
}

func executeEditReply(s *discordgo.Session, i *discordgo.InteractionCreate, deps Dependencies) {
	options, _ := parseOptions(i.ApplicationCommandData())

	matchType, okMatch := optionString(options, MatchTypeOptionName)
	rawToBeMatched, okKey := optionString(options, ToBeMatchedOptionName)
	oldAnswer, okOld := optionString(options, ToBeAnsweredOptionName)
	newAnswer, okNew := optionString(options, NewToBeAnsweredOptionName)
	toBeMatched := models.NormalizeMessage(rawToBeMatched)

	if !okMatch || !okKey || !okOld || !okNew || toBeMatched == "" || oldAnswer == "" || newAnswer == "" {
		respondEphemeral(s, i, deps.Logger, "Something went wrong. Please check your input.")
		return
	}

	match := models.MessageMatch{
		Message:      toBeMatched,
		IsExactMatch: models.IsExactMatchChoice(matchType),
	}

	if oldAnswer != newAnswer {
		ctx := context.Background()
		if err := deps.Store.AddElement(ctx, match, newAnswer); err != nil {
			deps.Logger.Errorw("Failed to add replacement reply", "error", err, "key", match)
			respondEphemeral(s, i, deps.Logger, "Something went wrong. Please check your input.")
			return
		}
		if err := deps.Store.RemoveElement(ctx, match, oldAnswer); err != nil {
			deps.Logger.Warnw("Couldn't delete old key-value", "key", match, "value", oldAnswer, "error", err)
			respondEphemeral(s, i, deps.Logger, "Something went wrong. Please check your input.")
			return
		}
		deps.Logger.Debugw("Reply replaced!",
			"match-type", matchType,
			"to-be-matched", toBeMatched,
			"to-be-answered", oldAnswer,
			"new-to-be-answered", newAnswer,
		)
		deps.KeyCache.Invalidate()
	}

	response := fmt.Sprintf("An `%s`-match was edited for `%s` with the response `%s` got changed to `%s`", matchType, toBeMatched, oldAnswer, newAnswer)
	respondEphemeral(s, i, deps.Logger, response)
}

func autocompleteEditReply(s *discordgo.Session, i *discordgo.InteractionCreate, deps Dependencies) {
	options, focused := parseOptions(i.ApplicationCommandData())
	if focused == nil {
		respondAutocomplete(s, i, deps.Logger, nil)
		return
	}

	ctx := context.Background()
	var choices []*discordgo.ApplicationCommandOptionChoice
	switch focused.Name {
	case ToBeMatchedOptionName:
		choices = buildKeyChoices(ctx, deps, focused.StringValue(), options, true)
	case ToBeAnsweredOptionName:
		choices = buildReplyChoices(ctx, deps, focused.StringValue(), options)
	default:
		deps.Logger.Errorw("Unsupported name for option found", "name", focused.Name)
	}

	respondAutocomplete(s, i, deps.Logger, choices)
}
