package services

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/kuzane/devops/internal/store"
	"github.com/kuzane/devops/model"
)

var ErrWebhookPathExists = errors.New("webhook path already exists")

type NoticeWebhooks interface {
	Create(ctx context.Context, webhook *model.NoticeWebhook) error
	Update(ctx context.Context, webhook *model.NoticeWebhook, fields ...string) error
	Delete(ctx context.Context, webhook *model.NoticeWebhook) error
	Find(ctx context.Context, opts *model.NoticeWebhookFindOptions) (*model.NoticeWebhook, error)
	List(ctx context.Context, opts *model.ListOptions) (*model.NoticeWebhookSet, error)
}

type NoticeWebhooksImpl struct {
	db *store.DB
}

func NewNoticeWebhooks(db *store.DB) NoticeWebhooks {
	return &NoticeWebhooksImpl{db: db}
}

func (s *NoticeWebhooksImpl) Create(ctx context.Context, webhook *model.NoticeWebhook) error {
	webhook.Path = strings.TrimSpace(webhook.Path)
	if webhook.Path == "" {
		return fmt.Errorf("webhook path is required")
	}

	var count int64
	if err := s.db.GetDB().WithContext(ctx).
		Model(&model.NoticeWebhook{}).
		Where("path = ?", webhook.Path).
		Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return ErrWebhookPathExists
	}

	return s.db.GetDB().WithContext(ctx).Create(webhook).Error
}

func (s *NoticeWebhooksImpl) Update(ctx context.Context, webhook *model.NoticeWebhook, fields ...string) error {
	if webhook == nil || webhook.Meta == nil || webhook.ID == 0 {
		return fmt.Errorf("webhook id is required")
	}

	if len(fields) == 0 {
		fields = []string{"name", "description", "type", "is_active", "schema", "sample", "path", "secret"}
	}

	checkPath := false
	for _, field := range fields {
		if field == "path" {
			checkPath = true
			break
		}
	}

	if checkPath {
		webhook.Path = strings.TrimSpace(webhook.Path)

		var count int64
		if err := s.db.GetDB().WithContext(ctx).
			Model(&model.NoticeWebhook{}).
			Where("path = ? AND id <> ?", webhook.Path, webhook.ID).
			Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return ErrWebhookPathExists
		}
	}

	return s.db.GetDB().WithContext(ctx).
		Model(webhook).
		Select(fields).
		Updates(webhook).Error
}

func (s *NoticeWebhooksImpl) Delete(ctx context.Context, webhook *model.NoticeWebhook) error {
	return s.db.GetDB().WithContext(ctx).Delete(webhook).Error
}

func (s *NoticeWebhooksImpl) Find(ctx context.Context, opts *model.NoticeWebhookFindOptions) (*model.NoticeWebhook, error) {
	db := s.db.GetDB().WithContext(ctx).Model(&model.NoticeWebhook{})

	if opts == nil {
		opts = &model.NoticeWebhookFindOptions{}
	}

	if opts.ID > 0 {
		db = db.Where("id = ?", opts.ID)
	}
	if opts.Name != "" {
		db = db.Where("name = ?", opts.Name)
	}
	if opts.Path != "" {
		db = db.Where("path = ?", opts.Path)
	}
	if opts.Type != "" {
		db = db.Where("type = ?", opts.Type)
	}
	if opts.Active != nil {
		db = db.Where("is_active = ?", *opts.Active)
	}

	var webhook model.NoticeWebhook
	if err := db.First(&webhook).Error; err != nil {
		return nil, err
	}
	return &webhook, nil
}

func (s *NoticeWebhooksImpl) List(ctx context.Context, opts *model.ListOptions) (*model.NoticeWebhookSet, error) {
	if opts == nil {
		opts = &model.ListOptions{Page: 1, PerPage: 20}
	}

	db := s.db.GetDB().WithContext(ctx).Model(&model.NoticeWebhook{})
	if opts.Keyword != "" {
		like := fmt.Sprintf("%%%s%%", opts.Keyword)
		db = db.Where("name LIKE ? OR path LIKE ?", like, like)
	}

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, err
	}

	if !opts.All {
		offset := (opts.Page - 1) * opts.PerPage
		db = db.Offset(offset).Limit(opts.PerPage)
	}

	db = db.Order("id DESC")

	var items []*model.NoticeWebhook
	if err := db.Find(&items).Error; err != nil {
		return nil, err
	}

	return &model.NoticeWebhookSet{Total: total, Items: items}, nil
}
