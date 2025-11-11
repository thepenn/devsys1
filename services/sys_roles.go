package services

import (
	"context"
	"errors"

	"github.com/kuzane/devops/internal/store"
	"github.com/kuzane/devops/model"
	"github.com/rs/zerolog/log"
	"gorm.io/gorm"
)

type Roles interface {
	Create(context.Context, *model.Role) error
	Delete(context.Context, *model.Role) error
	Update(context.Context, *model.Role, ...string) error
	List(context.Context, *model.ListOptions) (*model.RoleSet, error)
	Find(context.Context, *model.RoleFindOptions) (*model.Role, error)
	NameList(context.Context) ([]string, error)
}

type RolesImpl struct {
	db   *store.DB
	rbac RBAC
}

// NewRoles 创建角色服务
func NewRoles(db *store.DB, rbac RBAC) Roles {
	return &RolesImpl{db: db, rbac: rbac}
}

func (r *RolesImpl) Create(ctx context.Context, role *model.Role) error {
	err := r.db.GetDB().Transaction(func(tx *gorm.DB) error {
		var count int64
		if err := tx.Model(&model.Role{}).Where("name = ?", role.Name).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return errors.New("该角色已存在")
		}

		// 创建角色
		if err := tx.WithContext(ctx).Create(&role).Error; err != nil {
			return err
		}

		// 处理用户关联
		if len(role.Users) > 0 {
			if err := tx.Model(&role).Association("Users").Append(role.Users); err != nil {
				return err
			}
		}

		// 处理权限关联
		if len(role.Permissions) > 0 {
			if err := tx.Model(&role).Association("Permissions").Append(role.Permissions); err != nil {
				return err
			}
		}

		return nil
	})

	if err != nil {
		return err
	}

	if role.Status && r.rbac != nil {
		if err := r.rbac.ReloadRolePermissions(ctx, role.Name); err != nil {
			log.Error().Err(err).Str("role", role.Name).Msg("reload role permissions failed")
		}
	}

	return nil
}

func (r *RolesImpl) Delete(ctx context.Context, role *model.Role) error {
	if err := r.db.WithContext(ctx).Delete(&role).Error; err != nil {
		return err
	}

	if r.rbac != nil {
		if err := r.rbac.ReloadAllPermissions(ctx); err != nil {
			return err
		}
	}

	return nil
}

func (r *RolesImpl) Find(ctx context.Context, options *model.RoleFindOptions) (*model.Role, error) {
	out := &model.Role{}
	tx := r.db.WithContext(ctx)

	if options.ID != "" {
		if err := tx.Preload("Users").Preload("Permissions").Where("id=?", options.ID).First(&out).Error; err != nil {
			return nil, err
		}
	}
	if options.Name != "" {
		if err := tx.Preload("Users").Preload("Permissions").Where("name=?", options.Name).First(&out).Error; err != nil {
			return nil, err
		}
	}
	if options.Nickname != "" {
		if err := tx.Preload("Users").Preload("Permissions").Where("nickname=?", options.Nickname).First(&out).Error; err != nil {
			return nil, err
		}
	}

	return out, nil
}

func (r *RolesImpl) List(ctx context.Context, options *model.ListOptions) (*model.RoleSet, error) {
	var (
		roles []*model.Role
		total int64
		tx    = r.db.GetDB().WithContext(ctx).Model(&model.Role{})
	)

	if options.Keyword != "" {
		tx = tx.Where("name LIKE ? OR nickname LIKE ? OR description LIKE ?",
			"%"+options.Keyword+"%", "%"+options.Keyword+"%", "%"+options.Keyword+"%")
	}

	if err := tx.Count(&total).Error; err != nil {
		return nil, err
	}

	if !options.All {
		offset := (options.Page - 1) * options.PerPage
		tx = tx.Offset(offset).Limit(options.PerPage)
	}

	err := tx.Preload("Users").Preload("Permissions").Find(&roles).Error
	return &model.RoleSet{Total: total, Items: roles}, err
}

func (r *RolesImpl) Update(ctx context.Context, role *model.Role, selectFields ...string) error {
	var (
		tx  = r.db.GetDB().Model(&role).WithContext(ctx)
		err error
	)

	roleName := role.Name
	if roleName == "" {
		var existingRole model.Role
		if err := r.db.WithContext(ctx).Where("id = ?", role.ID).First(&existingRole).Error; err != nil {
			return err
		}
		roleName = existingRole.Name
	}

	// 处理用户关联
	if role.Users != nil {
		if err := tx.Association("Users").Replace(role.Users); err != nil {
			return err
		}
	}

	// 处理权限关联
	if role.Permissions != nil {
		if err := tx.Association("Permissions").Replace(role.Permissions); err != nil {
			return err
		}
	}

	// 执行数据库更新
	if len(selectFields) > 0 {
		err = tx.Select(selectFields).Updates(&role).Error
	} else {
		err = tx.Updates(&role).Error
	}

	if err != nil {
		return err
	}

	// 同步更新 RBAC
	if r.rbac != nil {
		if err := r.rbac.ReloadRolePermissions(ctx, roleName); err != nil {
			return err
		}
	}

	return nil
}

func (r *RolesImpl) NameList(ctx context.Context) (data []string, err error) {
	err = r.db.GetDB().WithContext(ctx).Model(&model.Role{}).Where("status=true").
		Select("name").Pluck("name", &data).Error

	return data, err
}
