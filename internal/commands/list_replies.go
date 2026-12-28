package commands

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/Tobias-Pe/discord-reply-bot/internal/models"
	"github.com/bwmarrin/discordgo"
)

func newListRepliesCommand(deps Dependencies) Command {
	cmd := &discordgo.ApplicationCommand{
		Name:        "list-replies",
		Description: "List all or some replies",
		Type:        discordgo.ChatApplicationCommand,
		Options: []*discordgo.ApplicationCommandOption{
			matchTypeOption("Select which type of match you want to list.", false),
			{
				Type:         discordgo.ApplicationCommandOptionString,
				Name:         ToBeMatchedOptionName,
				Description:  "Select which to-be-matched word you want to list.",
				Autocomplete: true,
			},
		},
	}

	return Command{
		Cmd: cmd,
		Callback: func(s *discordgo.Session, i *discordgo.InteractionCreate) {
			switch i.Type {
			case discordgo.InteractionApplicationCommand:
				executeListReplies(s, i, deps)
			case discordgo.InteractionApplicationCommandAutocomplete:
				autocompleteListReplies(s, i, deps)
			}
		},
	}
}

func executeListReplies(s *discordgo.Session, i *discordgo.InteractionCreate, deps Dependencies) {
	ctx := context.Background()
	options, _ := parseOptions(i.ApplicationCommandData())

	var currentSelectionKeys []models.MessageMatch
	if rawToBeMatched, ok := optionString(options, ToBeMatchedOptionName); ok {
		normalized := models.NormalizeMessage(rawToBeMatched)
		currentSelectionKeys = []models.MessageMatch{
			{Message: normalized, IsExactMatch: false},
			{Message: normalized, IsExactMatch: true},
		}
	} else {
		var err error
		currentSelectionKeys, err = deps.KeyCache.GetAllKeys(ctx)
		if err != nil {
			deps.Logger.Errorw("Couldn't get all keys", "error", err)
			respondEphemeral(s, i, deps.Logger, "Something went wrong :(")
			return
		}
	}

	if matchType, ok := optionString(options, MatchTypeOptionName); ok {
		isExactMatch := models.IsExactMatchChoice(matchType)
		filtered := make([]models.MessageMatch, 0, len(currentSelectionKeys))
		for _, key := range currentSelectionKeys {
			if key.IsExactMatch == isExactMatch {
				filtered = append(filtered, key)
			}
		}
		currentSelectionKeys = filtered
	}

	selectedCompleteData := make([]models.CompleteData, 0, len(currentSelectionKeys))
	for _, key := range currentSelectionKeys {
		values, err := deps.Store.GetAll(ctx, key)
		if err != nil {
			deps.Logger.Warnw("Couldn't get replies for key", "key", key, "error", err)
			continue
		}
		if len(values) > 0 {
			selectedCompleteData = append(selectedCompleteData, models.CompleteData{
				MessageMatch: key,
				Reply:        values,
			})
		}
	}

	jsonCompleteData, err := json.MarshalIndent(selectedCompleteData, "", "    ")
	if err != nil {
		deps.Logger.Errorw("Couldn't marshal replies JSON", "error", err)
		respondEphemeral(s, i, deps.Logger, "Something went wrong :(")
		return
	}

	err = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: "Here you go!",
			Files: []*discordgo.File{
				{
					ContentType: "application/json",
					Name:        "replies_query.json",
					Reader:      bytes.NewReader(jsonCompleteData),
				},
			},
			Flags: discordgo.MessageFlagsEphemeral,
		},
	})
	if err != nil {
		deps.Logger.Errorw("Error on responding", "error", err)
	}
}

func autocompleteListReplies(s *discordgo.Session, i *discordgo.InteractionCreate, deps Dependencies) {
	options, focused := parseOptions(i.ApplicationCommandData())
	if focused == nil {
		respondAutocomplete(s, i, deps.Logger, nil)
		return
	}

	var choices []*discordgo.ApplicationCommandOptionChoice
	if focused.Name == ToBeMatchedOptionName {
		choices = buildKeyChoices(context.Background(), deps, focused.StringValue(), options, false)
	}

	respondAutocomplete(s, i, deps.Logger, choices)
}
