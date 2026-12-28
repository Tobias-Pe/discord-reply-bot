package storage

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/Tobias-Pe/discord-reply-bot/internal/models"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

const defaultTimeout = 5 * time.Second

type Store interface {
	CheckConnection(ctx context.Context) error
	AddElement(ctx context.Context, key models.MessageMatch, value string) error
	RenameKey(ctx context.Context, key models.MessageMatch, newKey models.MessageMatch) error
	RemoveElement(ctx context.Context, key models.MessageMatch, value string) error
	RemoveKey(ctx context.Context, key models.MessageMatch) error
	GetAll(ctx context.Context, key models.MessageMatch) ([]string, error)
	GetAllKeys(ctx context.Context) ([]models.MessageMatch, error)
	Close() error
}

type Client struct {
	rdb    *redis.Client
	logger *zap.SugaredLogger
}

func NewClient(redisURL string, log *zap.SugaredLogger) (*Client, error) {
	if log == nil {
		log = zap.NewNop().Sugar()
	}

	var opts *redis.Options
	if strings.HasPrefix(redisURL, "redis://") || strings.HasPrefix(redisURL, "rediss://") {
		parsed, err := redis.ParseURL(redisURL)
		if err != nil {
			return nil, err
		}
		opts = parsed
	} else {
		opts = &redis.Options{
			Addr:     redisURL,
			Password: "", // no password set
			DB:       0,  // use default DB
		}
	}

	return &Client{
		rdb:    redis.NewClient(opts),
		logger: log,
	}, nil
}

func withTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	if ctx == nil {
		ctx = context.Background()
	}
	if _, hasDeadline := ctx.Deadline(); hasDeadline {
		return ctx, func() {}
	}
	return context.WithTimeout(ctx, defaultTimeout)
}

func (c *Client) Close() error {
	return c.rdb.Close()
}

func (c *Client) CheckConnection(ctx context.Context) error {
	ctx, cancel := withTimeout(ctx)
	defer cancel()
	return c.rdb.Ping(ctx).Err()
}

func (c *Client) AddElement(ctx context.Context, key models.MessageMatch, value string) error {
	ctx, cancel := withTimeout(ctx)
	defer cancel()

	marshal, err := json.Marshal(key)
	if err != nil {
		return err
	}

	return c.rdb.SAdd(ctx, string(marshal), value).Err()
}

func (c *Client) RenameKey(ctx context.Context, key models.MessageMatch, newKey models.MessageMatch) error {
	ctx, cancel := withTimeout(ctx)
	defer cancel()

	marshal, err := json.Marshal(key)
	if err != nil {
		return err
	}

	newMarshal, err := json.Marshal(newKey)
	if err != nil {
		return err
	}

	return c.rdb.Rename(ctx, string(marshal), string(newMarshal)).Err()
}

func (c *Client) RemoveElement(ctx context.Context, key models.MessageMatch, value string) error {
	ctx, cancel := withTimeout(ctx)
	defer cancel()

	marshal, err := json.Marshal(key)
	if err != nil {
		return err
	}

	return c.rdb.SRem(ctx, string(marshal), value).Err()
}

func (c *Client) RemoveKey(ctx context.Context, key models.MessageMatch) error {
	ctx, cancel := withTimeout(ctx)
	defer cancel()

	marshal, err := json.Marshal(key)
	if err != nil {
		return err
	}

	return c.rdb.Del(ctx, string(marshal)).Err()
}

func (c *Client) GetAll(ctx context.Context, key models.MessageMatch) ([]string, error) {
	ctx, cancel := withTimeout(ctx)
	defer cancel()

	marshal, err := json.Marshal(key)
	if err != nil {
		return nil, err
	}

	return c.rdb.SMembers(ctx, string(marshal)).Result()
}

func (c *Client) GetAllKeys(ctx context.Context) ([]models.MessageMatch, error) {
	ctx, cancel := withTimeout(ctx)
	defer cancel()

	var (
		cursor             uint64
		allMessageMatchers []models.MessageMatch
	)

	for {
		keys, nextCursor, err := c.rdb.Scan(ctx, cursor, "*", 100).Result()
		if err != nil {
			return nil, err
		}

		for _, rawKey := range keys {
			var messageMatch models.MessageMatch
			if err := json.Unmarshal([]byte(rawKey), &messageMatch); err != nil {
				c.logger.Warnw("Skipping unrecognized Redis key", "key", rawKey, "error", err)
				continue
			}
			allMessageMatchers = append(allMessageMatchers, messageMatch)
		}

		cursor = nextCursor
		if cursor == 0 {
			break
		}
	}

	return allMessageMatchers, nil
}
