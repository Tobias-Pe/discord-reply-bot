package commands

import (
	"context"
	"fmt"

	"github.com/Tobias-Pe/discord-reply-bot/internal/models"
	"github.com/bwmarrin/discordgo"
)

func newRemoveKeyCommand(deps Dependencies) Command {
	cmd := &discordgo.ApplicationCommand{
		Name:        "remove-key",
		Description: "Remove a key",
		Type:        discordgo.ChatApplicationCommand,
		Options: []*discordgo.ApplicationCommandOption{
			matchTypeOption("Select which type of match you want to delete.", true),
			{
				Type:         discordgo.ApplicationCommandOptionString,
				Name:         ToBeMatchedOptionName,
				Description:  "Select from which match you want to delete.",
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
				executeRemoveKey(s, i, deps)
			case discordgo.InteractionApplicationCommandAutocomplete:
				autocompleteRemoveKey(s, i, deps)
			}
		},
	}
}

func executeRemoveKey(s *discordgo.Session, i *discordgo.InteractionCreate, deps Dependencies) {
	options, _ := parseOptions(i.ApplicationCommandData())

	matchType, okMatch := optionString(options, MatchTypeOptionName)
	rawToBeMatched, okKey := optionString(options, ToBeMatchedOptionName)
	toBeMatched := models.NormalizeMessage(rawToBeMatched)

	if !okMatch || !okKey || toBeMatched == "" {
		respondEphemeral(s, i, deps.Logger, "Something went wrong. Please check your input.")
		return
	}

	match := models.MessageMatch{
		Message:      toBeMatched,
		IsExactMatch: models.IsExactMatchChoice(matchType),
	}

	if err := deps.Store.RemoveKey(context.Background(), match); err != nil {
		deps.Logger.Warnw("Couldn't delete key", "key", match, "error", err)
		respondEphemeral(s, i, deps.Logger, "Something went wrong. Please check your input.")
		return
	}

	deps.Logger.Debugw("Key removed!", "to-be-matched", match)
	deps.KeyCache.Invalidate()

	response := fmt.Sprintf("The key `%s` got removed", toBeMatched)
	respondEphemeral(s, i, deps.Logger, response)
}

func autocompleteRemoveKey(s *discordgo.Session, i *discordgo.InteractionCreate, deps Dependencies) {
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
