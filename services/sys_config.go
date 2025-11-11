package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/kuzane/devops/internal/cache"
	"github.com/kuzane/devops/internal/store"
	"github.com/kuzane/devops/model"
	"gorm.io/gorm"
)

type Configs interface {
	Set(context.Context, *model.SysConfig) error
	Delete(context.Context, *model.SysConfig) error
	List(context.Context, *model.ListOptions) (*model.ConfigSet, error)
	Get(context.Context, string) (string, error)
	PreloadConfigs(ctx context.Context) error
	ReloadConfigs(ctx context.Context) error
}

type ConfigsImpl struct {
	db    *store.DB
	cache *cache.MemoryCache
}

// NewConfigs 创建配置服务
func NewConfigs(db *store.DB) Configs {
	return &ConfigsImpl{
		db:    db,
		cache: cache.NewMemoryCache(),
	}
}

func (c *ConfigsImpl) Set(ctx context.Context, config *model.SysConfig) error {
	return c.db.GetDB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 确保 Meta 字段不为空
		if config.Meta == nil {
			config.Meta = &model.Meta{}
		}

		var existingConfig model.SysConfig
		err := tx.Where("config_key = ?", config.ConfigKey).First(&existingConfig).Error

		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				// 不存在，创建新配置
				if err := tx.Create(config).Error; err != nil {
					return err
				}
			} else {
				return err
			}
		} else {
			// 存在，更新配置
			if err := tx.Model(&existingConfig).Updates(config).Error; err != nil {
				return err
			}
		}

		// 更新缓存
		c.cache.Set(config.ConfigKey, config.ConfigValue)

		return nil
	})
}

func (c *ConfigsImpl) Delete(ctx context.Context, config *model.SysConfig) error {
	err := c.db.WithContext(ctx).Delete(config).Error
	if err != nil {
		return err
	}

	// 从缓存中删除
	c.cache.Delete(config.ConfigKey)

	return nil
}

func (c *ConfigsImpl) List(ctx context.Context, options *model.ListOptions) (*model.ConfigSet, error) {
	var (
		configs []*model.SysConfig
		total   int64
		tx      = c.db.GetDB().WithContext(ctx).Model(&model.SysConfig{})
	)

	// 关键词搜索
	if options.Keyword != "" {
		tx = tx.Where("config_key LIKE ? OR config_name LIKE ? OR description LIKE ?",
			"%"+options.Keyword+"%", "%"+options.Keyword+"%", "%"+options.Keyword+"%")
	}

	// 获取总数
	if err := tx.Count(&total).Error; err != nil {
		return nil, err
	}

	// 分页处理
	if !options.All {
		offset := (options.Page - 1) * options.PerPage
		tx = tx.Offset(offset).Limit(options.PerPage)
	}

	// 查询数据
	err := tx.Find(&configs).Error
	return &model.ConfigSet{Total: total, Items: configs}, err
}

func (c *ConfigsImpl) Get(ctx context.Context, configKey string) (string, error) {
	// 优先从预加载缓存中获取
	if value, exists := c.cache.Get(configKey); exists {
		if strValue, ok := value.(string); ok {
			return strValue, nil
		}
	}

	// 预加载缓存中没有，从数据库获取
	var config model.SysConfig
	err := c.db.GetDB().WithContext(ctx).Where("config_key = ?", configKey).First(&config).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", fmt.Errorf("配置项不存在: %s", configKey)
		}
		return "", err
	}

	// 更新缓存
	c.cache.Set(configKey, config.ConfigValue)

	return config.ConfigValue, nil
}

// PreloadConfigs 预加载系统配置到内存
func (c *ConfigsImpl) PreloadConfigs(ctx context.Context) error {
	// 批量查询配置
	var configs []model.SysConfig
	err := c.db.GetDB().WithContext(ctx).Where("config_key IN ?", PreloadConfigKeys).Find(&configs).Error
	if err != nil {
		return fmt.Errorf("预加载配置失败: %v", err)
	}

	// 更新缓存
	for _, config := range configs {
		c.cache.Set(config.ConfigKey, config.ConfigValue)
	}

	return nil
}

// ReloadConfigs 重新加载所有配置
func (c *ConfigsImpl) ReloadConfigs(ctx context.Context) error {
	// 清空缓存
	c.cache.Clear()

	// 重新预加载
	return c.PreloadConfigs(ctx)
}
