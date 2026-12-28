package commands

import (
	"context"

	"github.com/Tobias-Pe/discord-reply-bot/internal/models"
	"github.com/Tobias-Pe/discord-reply-bot/internal/storage"
	"github.com/bwmarrin/discordgo"
	"go.uber.org/zap"
)

const (
	MatchTypeOptionName       = "match-type"
	ToBeMatchedOptionName     = "to-be-matched"
	ToBeAnsweredOptionName    = "to-be-answered"
	NewToBeMatchedOptionName  = "new-to-be-matched"
	NewToBeAnsweredOptionName = "new-to-be-answered"
)

type KeyCache interface {
	GetAllKeys(ctx context.Context) ([]models.MessageMatch, error)
	Invalidate()
}

type LastMessagesProvider interface {
	GetLastMessages() []string
}

type Dependencies struct {
	Store        storage.Store
	KeyCache     KeyCache
	LastMessages LastMessagesProvider
	Logger       *zap.SugaredLogger
}

type Command struct {
	Cmd      *discordgo.ApplicationCommand
	Callback func(s *discordgo.Session, i *discordgo.InteractionCreate)
}

func All(deps Dependencies) []Command {
	if deps.Logger == nil {
		deps.Logger = zap.NewNop().Sugar()
	}
	return []Command{
		newAddReplyCommand(deps),
		newRemoveKeyCommand(deps),
		newRemoveReplyCommand(deps),
		newListRepliesCommand(deps),
		newEditReplyCommand(deps),
		newEditKeyCommand(deps),
	}
}

func matchTypeOption(description string, required bool) *discordgo.ApplicationCommandOption {
	choices := make([]*discordgo.ApplicationCommandOptionChoice, 0, len(models.AllMatchChoices))
	for _, choice := range models.AllMatchChoices {
		choices = append(choices, &discordgo.ApplicationCommandOptionChoice{
			Name:  choice,
			Value: choice,
		})
	}
	return &discordgo.ApplicationCommandOption{
		Type:        discordgo.ApplicationCommandOptionString,
		Name:        MatchTypeOptionName,
		Description: description,
		Required:    required,
		Choices:     choices,
	}
}

func parseOptions(data discordgo.ApplicationCommandInteractionData) (map[string]*discordgo.ApplicationCommandInteractionDataOption, *discordgo.ApplicationCommandInteractionDataOption) {
	optionMap := make(map[string]*discordgo.ApplicationCommandInteractionDataOption, len(data.Options))
	var focused *discordgo.ApplicationCommandInteractionDataOption
	for _, option := range data.Options {
		if option.Focused {
			focused = option
		}
		optionMap[option.Name] = option
	}
	return optionMap, focused
}

func optionString(options map[string]*discordgo.ApplicationCommandInteractionDataOption, name string) (string, bool) {
	opt, ok := options[name]
	if !ok || opt == nil {
		return "", false
	}
	return opt.StringValue(), true
}

func respondEphemeral(s *discordgo.Session, i *discordgo.InteractionCreate, log *zap.SugaredLogger, content string) {
	err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Flags:   discordgo.MessageFlagsEphemeral,
			Content: content,
		},
	})
	if err != nil {
		log.Errorw("Error on responding", "error", err)
	}
}

func respondAutocomplete(s *discordgo.Session, i *discordgo.InteractionCreate, log *zap.SugaredLogger, choices []*discordgo.ApplicationCommandOptionChoice) {
	err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionApplicationCommandAutocompleteResult,
		Data: &discordgo.InteractionResponseData{
			Choices: choices,
		},
	})
	if err != nil {
		log.Errorw("Error on responding with choices", "error", err)
	}
}
