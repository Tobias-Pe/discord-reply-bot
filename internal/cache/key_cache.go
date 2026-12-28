package cache

import (
	"context"
	"slices"
	"sync"

	"github.com/Tobias-Pe/discord-reply-bot/internal/models"
	"go.uber.org/zap"
)

type KeyFetcher interface {
	GetAllKeys(ctx context.Context) ([]models.MessageMatch, error)
}

type KeyCache struct {
	mu          sync.RWMutex
	needsUpdate bool
	cachedKeys  []models.MessageMatch
	fetcher     KeyFetcher
	logger      *zap.SugaredLogger
}

func NewKeyCache(fetcher KeyFetcher, log *zap.SugaredLogger) *KeyCache {
	if log == nil {
		log = zap.NewNop().Sugar()
	}
	return &KeyCache{
		needsUpdate: true,
		fetcher:     fetcher,
		logger:      log,
	}
}

func (c *KeyCache) GetAllKeys(ctx context.Context) ([]models.MessageMatch, error) {
	c.mu.RLock()
	if !c.needsUpdate {
		result := slices.Clone(c.cachedKeys)
		c.mu.RUnlock()
		return result, nil
	}
	c.mu.RUnlock()

	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.needsUpdate {
		return slices.Clone(c.cachedKeys), nil
	}

	keys, err := c.fetcher.GetAllKeys(ctx)
	if err != nil {
		return nil, err
	}

	c.cachedKeys = keys
	c.needsUpdate = false
	c.logger.Debug("Cache Updated")
	return slices.Clone(c.cachedKeys), nil
}

func (c *KeyCache) Invalidate() {
	c.mu.Lock()
	c.needsUpdate = true
	c.mu.Unlock()
	c.logger.Debug("Cache Invalidated")
}
