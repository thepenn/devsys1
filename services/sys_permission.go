package services

import (
	"context"
	"errors"

	"github.com/kuzane/devops/internal/store"
	"github.com/kuzane/devops/model"
	"gorm.io/gorm"
)

type Permissions interface {
	Set(context.Context, *model.Permission) error
	List(context.Context, *model.ListOptions) (*model.PermissionSet, error)
	Tree(ctx context.Context) ([]model.PermissionTreeNode, error)
}

type PermissionsImpl struct {
	db *store.DB
}

// NewPermissions 创建权限服务
func NewPermissions(db *store.DB) Permissions {
	return &PermissionsImpl{db: db}
}

func (p *PermissionsImpl) Set(ctx context.Context, permission *model.Permission) error {
	return p.db.GetDB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var existingPermission model.Permission
		err := tx.Where("identity = ?", permission.Identity).First(&existingPermission).Error

		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				// 不存在，创建新权限
				return tx.Create(permission).Error
			}
			return err
		}

		// 存在，更新权限
		return tx.Model(&existingPermission).Updates(permission).Error
	})
}

func (p *PermissionsImpl) List(ctx context.Context, options *model.ListOptions) (*model.PermissionSet, error) {
	var (
		permissions []*model.Permission
		total       int64
		tx          = p.db.GetDB().WithContext(ctx).Model(&model.Permission{})
	)

	// 关键词搜索
	if options.Keyword != "" {
		tx = tx.Where("identity LIKE ? OR path LIKE ? OR module LIKE ? OR kind LIKE ? OR description LIKE ?",
			"%"+options.Keyword+"%", "%"+options.Keyword+"%", "%"+options.Keyword+"%", "%"+options.Keyword+"%", "%"+options.Keyword+"%")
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
	err := tx.Find(&permissions).Error
	return &model.PermissionSet{Total: total, Items: permissions}, err
}

func (p *PermissionsImpl) Tree(ctx context.Context) ([]model.PermissionTreeNode, error) {
	var permissions []*model.Permission
	if err := p.db.GetDB().Model(&model.Permission{}).WithContext(ctx).Find(&permissions).Error; err != nil {
		return nil, err
	}

	return p.generateTree(permissions), nil
}

// GenerateTree 权限树
func (p *PermissionsImpl) generateTree(permissions []*model.Permission) []model.PermissionTreeNode {
	tree := make(map[string]map[string][]model.PermissionTreeNode)

	for _, ep := range permissions {
		if tree[ep.Module] == nil {
			tree[ep.Module] = make(map[string][]model.PermissionTreeNode)
		}

		node := model.PermissionTreeNode{
			Value: ep.Identity,
			Label: ep.Description,
		}

		tree[ep.Module][ep.Kind] = append(tree[ep.Module][ep.Kind], node)
	}

	// 转换为最终结果格式
	var result []model.PermissionTreeNode
	for module, kinds := range tree {
		moduleNode := model.PermissionTreeNode{
			Value: module,
			Label: module,
		}

		for kind, nodes := range kinds {
			kindNode := model.PermissionTreeNode{
				Value:    kind,
				Label:    kind,
				Children: nodes,
			}
			moduleNode.Children = append(moduleNode.Children, kindNode)
		}

		result = append(result, moduleNode)
	}

	return result
}
