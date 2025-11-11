package cache

import (
	"context"
	"sync"
	"time"

	"github.com/rs/zerolog/log"
)

// Cache 通用缓存接口
type Cache interface {
	Get(key string) (interface{}, bool)
	Set(key string, value interface{})
	Delete(key string)
	Clear()
	Keys() []string
	Len() int
}

// MemoryCache 内存缓存实现
type MemoryCache struct {
	data map[string]interface{}
	mu   sync.RWMutex
}

// NewMemoryCache 创建内存缓存
func NewMemoryCache() *MemoryCache {
	return &MemoryCache{
		data: make(map[string]interface{}),
	}
}

// Get 获取缓存值
func (c *MemoryCache) Get(key string) (interface{}, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	value, ok := c.data[key]
	return value, ok
}

// Set 设置缓存值
func (c *MemoryCache) Set(key string, value interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data[key] = value
}

// Delete 删除缓存
func (c *MemoryCache) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.data, key)
}

// Clear 清空缓存
func (c *MemoryCache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data = make(map[string]interface{})
}

// Keys 获取所有键
func (c *MemoryCache) Keys() []string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	keys := make([]string, 0, len(c.data))
	for k := range c.data {
		keys = append(keys, k)
	}
	return keys
}

// Len 获取缓存数量
func (c *MemoryCache) Len() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.data)
}

// ReloadFunc 重新加载缓存的函数类型
type ReloadFunc func(ctx context.Context) error

// AutoReloadCache 支持自动重载的缓存
type AutoReloadCache struct {
	*MemoryCache
	reloadFunc   ReloadFunc
	reloadPeriod time.Duration
	stopCh       chan struct{}
	ctx          context.Context
	cancel       context.CancelFunc
}

// NewAutoReloadCache 创建支持自动重载的缓存
func NewAutoReloadCache(reloadFunc ReloadFunc, reloadPeriod time.Duration) *AutoReloadCache {
	ctx, cancel := context.WithCancel(context.Background())
	return &AutoReloadCache{
		MemoryCache:  NewMemoryCache(),
		reloadFunc:   reloadFunc,
		reloadPeriod: reloadPeriod,
		stopCh:       make(chan struct{}),
		ctx:          ctx,
		cancel:       cancel,
	}
}

// Start 启动自动重载
func (c *AutoReloadCache) Start() error {
	// 初始加载
	if err := c.reloadFunc(c.ctx); err != nil {
		return err
	}

	// 启动定期重载
	go c.reloadLoop()

	log.Info().
		Dur("period", c.reloadPeriod).
		Msg("Auto-reload cache started")
	return nil
}

// Stop 停止自动重载
func (c *AutoReloadCache) Stop() {
	c.cancel()
	close(c.stopCh)
	log.Info().Msg("Auto-reload cache stopped")
}

// reloadLoop 定期重载循环
func (c *AutoReloadCache) reloadLoop() {
	ticker := time.NewTicker(c.reloadPeriod)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if err := c.reloadFunc(c.ctx); err != nil {
				log.Error().Err(err).Msg("cache reload failed")
			} else {
				log.Debug().Msg("cache reloaded successfully")
			}
		case <-c.stopCh:
			return
		case <-c.ctx.Done():
			return
		}
	}
}

// Reload 手动触发重载
func (c *AutoReloadCache) Reload() error {
	return c.reloadFunc(c.ctx)
}
