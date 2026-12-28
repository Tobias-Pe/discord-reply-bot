package commands

import (
	"context"
	"fmt"

	"github.com/Tobias-Pe/discord-reply-bot/internal/models"
	"github.com/bwmarrin/discordgo"
)

func newRemoveReplyCommand(deps Dependencies) Command {
	cmd := &discordgo.ApplicationCommand{
		Name:        "remove-reply",
		Description: "Remove a reply",
		Type:        discordgo.ChatApplicationCommand,
		Options: []*discordgo.ApplicationCommandOption{
			matchTypeOption("Select which type of match you want to delete.", true),
			{
				Type:         discordgo.ApplicationCommandOptionString,
				Name:         ToBeMatchedOptionName,
				Description:  "Select from which match you want to delete an entry.",
				Required:     true,
				Autocomplete: true,
			},
			{
				Type:         discordgo.ApplicationCommandOptionString,
				Name:         ToBeAnsweredOptionName,
				Description:  "Select which answer you want to delete.",
				Required:     true,
				Autocomplete: true,
			},
		},
	}

	return Command{
		Cmd: cmd,
		Callback: func(s *discordgo.Session, i *discordgo.InteractionCreate) {
			switch i.Type {
			case discordgo.InteractionApplicationCommand:
				executeRemoveReply(s, i, deps)
			case discordgo.InteractionApplicationCommandAutocomplete:
				autocompleteRemoveReply(s, i, deps)
			}
		},
	}
}

func executeRemoveReply(s *discordgo.Session, i *discordgo.InteractionCreate, deps Dependencies) {
	options, _ := parseOptions(i.ApplicationCommandData())

	matchType, okMatch := optionString(options, MatchTypeOptionName)
	rawToBeMatched, okKey := optionString(options, ToBeMatchedOptionName)
	toBeAnswered, okAnswer := optionString(options, ToBeAnsweredOptionName)
	toBeMatched := models.NormalizeMessage(rawToBeMatched)

	if !okMatch || !okKey || !okAnswer || toBeMatched == "" || toBeAnswered == "" {
		respondEphemeral(s, i, deps.Logger, "Something went wrong. Please check your input.")
		return
	}

	match := models.MessageMatch{
		Message:      toBeMatched,
		IsExactMatch: models.IsExactMatchChoice(matchType),
	}

	if err := deps.Store.RemoveElement(context.Background(), match, toBeAnswered); err != nil {
		deps.Logger.Warnw("Couldn't delete key-value", "key", match, "value", toBeAnswered, "error", err)
		respondEphemeral(s, i, deps.Logger, "Something went wrong. Please check your input.")
		return
	}

	deps.Logger.Debugw("Reply removed!", "to-be-matched", match, "to-be-answered", toBeAnswered)
	deps.KeyCache.Invalidate()

	response := fmt.Sprintf("The value `%s` for key `%s` got removed", toBeAnswered, toBeMatched)
	respondEphemeral(s, i, deps.Logger, response)
}

func autocompleteRemoveReply(s *discordgo.Session, i *discordgo.InteractionCreate, deps Dependencies) {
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
