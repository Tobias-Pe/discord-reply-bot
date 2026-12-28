package main

import (
	"context"
	"flag"
	"os"
	"os/signal"
	"syscall"

	"github.com/Tobias-Pe/discord-reply-bot/internal/cache"
	"github.com/Tobias-Pe/discord-reply-bot/internal/commands"
	"github.com/Tobias-Pe/discord-reply-bot/internal/handler/messages"
	"github.com/Tobias-Pe/discord-reply-bot/internal/logger"
	"github.com/Tobias-Pe/discord-reply-bot/internal/storage"
	"github.com/bwmarrin/discordgo"
	"go.uber.org/zap"
)

type config struct {
	BotToken string
	GuildID  string
	RedisURL string
}

func loadConfig() config {
	guildFlag := flag.String("guild", "", "Test guild ID. If not passed - bot registers applicationCommands globally")
	tokenFlag := flag.String("token", "", "Bot access token")
	redisFlag := flag.String("redis", "", "Redis url")
	flag.Parse()

	cfg := config{
		BotToken: *tokenFlag,
		GuildID:  *guildFlag,
		RedisURL: *redisFlag,
	}

	if cfg.BotToken == "" {
		cfg.BotToken = os.Getenv("DISCORD_BOT_TOKEN")
	}
	if cfg.GuildID == "" {
		cfg.GuildID = os.Getenv("DISCORD_GUILD_ID")
	}
	if cfg.RedisURL == "" {
		cfg.RedisURL = os.Getenv("REDIS_URL")
	}

	return cfg
}

func main() {
	logger.InitLogger()
	log := logger.Logger
	defer func(l *zap.SugaredLogger) {
		_ = l.Sync()
	}(log)

	cfg := loadConfig()
	if cfg.BotToken == "" {
		log.Fatal("No Discord bot token set! Provide -token or DISCORD_BOT_TOKEN.")
	}
	if cfg.RedisURL == "" {
		log.Fatal("No Redis URL set! Provide -redis or REDIS_URL.")
	}

	store, err := storage.NewClient(cfg.RedisURL, log)
	if err != nil {
		log.Fatalf("Invalid Redis URL %q: %v", cfg.RedisURL, err)
	}
	defer func() {
		if closeErr := store.Close(); closeErr != nil {
			log.Warnw("Error closing Redis client", "error", closeErr)
		}
	}()

	if err := store.CheckConnection(context.Background()); err != nil {
		log.Fatalf("Redis not reachable at %s: %v", cfg.RedisURL, err)
	}

	keyCache := cache.NewKeyCache(store, log)
	messageHandler := messages.NewHandler(keyCache, store, log)

	registeredCommands := commands.All(commands.Dependencies{
		Store:        store,
		KeyCache:     keyCache,
		LastMessages: messageHandler,
		Logger:       log,
	})

	applicationCommands := make([]*discordgo.ApplicationCommand, 0, len(registeredCommands))
	commandHandlers := make(map[string]func(s *discordgo.Session, i *discordgo.InteractionCreate), len(registeredCommands))
	for _, cmd := range registeredCommands {
		applicationCommands = append(applicationCommands, cmd.Cmd)
		commandHandlers[cmd.Cmd.Name] = cmd.Callback
	}

	session, err := discordgo.New("Bot " + cfg.BotToken)
	if err != nil {
		log.Fatalf("Invalid bot parameters: %v", err)
	}

	// MessageContent is a privileged intent required to read guild message text for auto-replies.
	session.Identify.Intents = discordgo.IntentsGuildMessages | discordgo.IntentMessageContent

	session.AddHandler(func(s *discordgo.Session, _ *discordgo.Ready) {
		if s.State.User.Discriminator != "" && s.State.User.Discriminator != "0" {
			log.Infof("Logged in as: %s#%s", s.State.User.Username, s.State.User.Discriminator)
		} else {
			log.Infof("Logged in as: %s", s.State.User.Username)
		}
	})

	session.AddHandler(func(s *discordgo.Session, i *discordgo.InteractionCreate) {
		if i.Type != discordgo.InteractionApplicationCommand && i.Type != discordgo.InteractionApplicationCommandAutocomplete {
			return
		}
		if handler, ok := commandHandlers[i.ApplicationCommandData().Name]; ok {
			handler(s, i)
		}
	})

	session.AddHandler(messageHandler.MessageCreate)

	if err := session.Open(); err != nil {
		log.Fatalf("Cannot open the session: %v", err)
	}
	defer func() {
		if closeErr := session.Close(); closeErr != nil {
			log.Warnw("Error closing Discord session", "error", closeErr)
		}
	}()

	if cfg.GuildID == "" {
		log.Info("Registering global application commands...")
	} else {
		log.Infow("Registering guild application commands...", "guildID", cfg.GuildID)
	}
	if _, err := session.ApplicationCommandBulkOverwrite(session.State.User.ID, cfg.GuildID, applicationCommands); err != nil {
		log.Fatalf("Couldn't register application commands: %v", err)
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	log.Info("Bot is running. Press Ctrl+C to exit.")
	<-stop

	log.Info("Gracefully shutting down.")
}
