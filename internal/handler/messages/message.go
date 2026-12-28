package messages

import (
	"context"
	"math/rand/v2"
	"slices"
	"strings"
	"sync"

	"github.com/Tobias-Pe/discord-reply-bot/internal/models"
	"github.com/bwmarrin/discordgo"
	"go.uber.org/zap"
)

const messagesToKeepInLastMessages = 10

type KeyProvider interface {
	GetAllKeys(ctx context.Context) ([]models.MessageMatch, error)
}

type ReplyStore interface {
	GetAll(ctx context.Context, key models.MessageMatch) ([]string, error)
}

type Handler struct {
	mu           sync.RWMutex
	lastMessages []string
	keyProvider  KeyProvider
	store        ReplyStore
	logger       *zap.SugaredLogger
}

func NewHandler(keyProvider KeyProvider, store ReplyStore, log *zap.SugaredLogger) *Handler {
	if log == nil {
		log = zap.NewNop().Sugar()
	}
	return &Handler{
		keyProvider: keyProvider,
		store:       store,
		logger:      log,
	}
}

func (h *Handler) MessageCreate(s *discordgo.Session, m *discordgo.MessageCreate) {
	if m == nil || m.Author == nil {
		return
	}

	// Ignore all messages created by the bot itself
	if s.State != nil && s.State.User != nil && m.Author.ID == s.State.User.ID {
		return
	}

	transformedInput := models.NormalizeMessage(m.Content)
	if transformedInput == "" {
		return
	}

	h.updateLastMessages(transformedInput)

	ctx := context.Background()
	allKeys, err := h.keyProvider.GetAllKeys(ctx)
	if err != nil {
		h.logger.Warnw("Couldn't fetch all keys", "error", err)
		return
	}

	possibleResponses := h.getPossibleResponses(ctx, allKeys, transformedInput)
	h.respondOnDiscord(s, m, possibleResponses)
}

func (h *Handler) respondOnDiscord(s *discordgo.Session, m *discordgo.MessageCreate, possibleResponses []string) {
	if len(possibleResponses) == 0 {
		return
	}
	randomIndex := rand.IntN(len(possibleResponses))
	if _, err := s.ChannelMessageSend(m.ChannelID, possibleResponses[randomIndex]); err != nil {
		h.logger.Warnw("Couldn't send reply message on Discord", "channelID", m.ChannelID, "error", err)
	}
}

func (h *Handler) getPossibleResponses(ctx context.Context, allKeys []models.MessageMatch, transformedInput string) []string {
	var possibleResponses []string
	for _, key := range allKeys {
		if matchesInput(key, transformedInput) {
			keysResponses, err := h.store.GetAll(ctx, key)
			if err != nil {
				h.logger.Warnw("Couldn't fetch all values from Redis", "error", err, "key", key)
				continue
			}
			possibleResponses = append(possibleResponses, keysResponses...)
		}
	}
	return possibleResponses
}

func matchesInput(key models.MessageMatch, transformedInput string) bool {
	if key.Message == "" {
		return false
	}
	if key.IsExactMatch {
		return transformedInput == key.Message
	}
	return strings.Contains(transformedInput, key.Message)
}

func (h *Handler) updateLastMessages(transformedInput string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.lastMessages = append(h.lastMessages, transformedInput)
	if len(h.lastMessages) > messagesToKeepInLastMessages {
		h.lastMessages = h.lastMessages[len(h.lastMessages)-messagesToKeepInLastMessages:]
	}
}

func (h *Handler) GetLastMessages() []string {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return slices.Clone(h.lastMessages)
}
