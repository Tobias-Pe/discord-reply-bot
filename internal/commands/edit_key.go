package commands

import (
	"context"
	"fmt"

	"github.com/Tobias-Pe/discord-reply-bot/internal/models"
	"github.com/bwmarrin/discordgo"
)

func newEditKeyCommand(deps Dependencies) Command {
	cmd := &discordgo.ApplicationCommand{
		Name:        "edit-key",
		Description: "Edit a key to a strict or not so strict matched message",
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
				Type:        discordgo.ApplicationCommandOptionString,
				Name:        NewToBeMatchedOptionName,
				Description: "What do you want to match instead?",
				Required:    true,
			},
		},
	}

	return Command{
		Cmd: cmd,
		Callback: func(s *discordgo.Session, i *discordgo.InteractionCreate) {
			switch i.Type {
			case discordgo.InteractionApplicationCommand:
				executeEditKey(s, i, deps)
			case discordgo.InteractionApplicationCommandAutocomplete:
				autocompleteEditKey(s, i, deps)
			}
		},
	}
}

func executeEditKey(s *discordgo.Session, i *discordgo.InteractionCreate, deps Dependencies) {
	options, _ := parseOptions(i.ApplicationCommandData())

	matchType, okMatch := optionString(options, MatchTypeOptionName)
	rawOldKey, okOld := optionString(options, ToBeMatchedOptionName)
	rawNewKey, okNew := optionString(options, NewToBeMatchedOptionName)

	oldKey := models.NormalizeMessage(rawOldKey)
	newKey := models.NormalizeMessage(rawNewKey)

	if !okMatch || !okOld || !okNew || oldKey == "" || newKey == "" {
		respondEphemeral(s, i, deps.Logger, "Something went wrong. Please check your input.")
		return
	}

	isExactMatch := models.IsExactMatchChoice(matchType)
	if oldKey != newKey {
		err := deps.Store.RenameKey(
			context.Background(),
			models.MessageMatch{Message: oldKey, IsExactMatch: isExactMatch},
			models.MessageMatch{Message: newKey, IsExactMatch: isExactMatch},
		)
		if err != nil {
			deps.Logger.Errorw("Failed to rename key", "error", err, "oldKey", oldKey, "newKey", newKey)
			respondEphemeral(s, i, deps.Logger, "Something went wrong. Please check your input.")
			return
		}
		deps.Logger.Debugw("Key replaced!", "match-type", matchType, "to-be-matched", oldKey, "new-to-be-matched", newKey)
		deps.KeyCache.Invalidate()
	}

	response := fmt.Sprintf("An `%s`-match got changed from `%s` to `%s`", matchType, oldKey, newKey)
	respondEphemeral(s, i, deps.Logger, response)
}

func autocompleteEditKey(s *discordgo.Session, i *discordgo.InteractionCreate, deps Dependencies) {
	options, focused := parseOptions(i.ApplicationCommandData())
	if focused == nil {
		respondAutocomplete(s, i, deps.Logger, nil)
		return
	}

	var choices []*discordgo.ApplicationCommandOptionChoice
	if focused.Name == ToBeMatchedOptionName {
		choices = buildKeyChoices(context.Background(), deps, focused.StringValue(), options, true)
	}

	respondAutocomplete(s, i, deps.Logger, choices)
}
