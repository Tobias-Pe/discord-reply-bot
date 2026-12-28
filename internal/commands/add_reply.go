package commands

import (
	"context"
	"fmt"

	"github.com/Tobias-Pe/discord-reply-bot/internal/models"
	"github.com/bwmarrin/discordgo"
)

func newAddReplyCommand(deps Dependencies) Command {
	cmd := &discordgo.ApplicationCommand{
		Name:        "add-reply",
		Description: "Add a reply to a strict or not so strict matched message",
		Type:        discordgo.ChatApplicationCommand,
		Options: []*discordgo.ApplicationCommandOption{
			matchTypeOption("How the message should be matched. Choose one of the options!", true),
			{
				Type:         discordgo.ApplicationCommandOptionString,
				Name:         ToBeMatchedOptionName,
				Description:  "What needs to be matched. Choose one of the last few messages or write your own!",
				Required:     true,
				Autocomplete: true,
			},
			{
				Type:        discordgo.ApplicationCommandOptionString,
				Name:        ToBeAnsweredOptionName,
				Description: "What needs to be answered.",
				Required:    true,
			},
		},
	}

	return Command{
		Cmd: cmd,
		Callback: func(s *discordgo.Session, i *discordgo.InteractionCreate) {
			switch i.Type {
			case discordgo.InteractionApplicationCommand:
				executeAddReply(s, i, deps)
			case discordgo.InteractionApplicationCommandAutocomplete:
				autocompleteAddReply(s, i, deps)
			}
		},
	}
}

func executeAddReply(s *discordgo.Session, i *discordgo.InteractionCreate, deps Dependencies) {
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

	if err := deps.Store.AddElement(context.Background(), match, toBeAnswered); err != nil {
		deps.Logger.Errorw("Failed to add reply", "error", err, "match", match)
		respondEphemeral(s, i, deps.Logger, "Something went wrong. Please check your input.")
		return
	}

	deps.Logger.Debugw("Reply Added!",
		"match-type", matchType,
		"to-be-matched", toBeMatched,
		"to-be-answered", toBeAnswered,
	)
	deps.KeyCache.Invalidate()

	response := fmt.Sprintf("An `%s`-match was added for `%s` with the response `%s`", matchType, toBeMatched, toBeAnswered)
	respondEphemeral(s, i, deps.Logger, response)
}

func autocompleteAddReply(s *discordgo.Session, i *discordgo.InteractionCreate, deps Dependencies) {
	_, focused := parseOptions(i.ApplicationCommandData())
	if focused == nil {
		respondAutocomplete(s, i, deps.Logger, nil)
		return
	}

	var choices []*discordgo.ApplicationCommandOptionChoice
	if focused.Name == ToBeMatchedOptionName {
		var recent []string
		if deps.LastMessages != nil {
			recent = deps.LastMessages.GetLastMessages()
		}
		choices = buildAutocompleteChoices(focused.StringValue(), true, recent)
	}

	respondAutocomplete(s, i, deps.Logger, choices)
}
