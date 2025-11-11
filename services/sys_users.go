package services

import (
	"context"
	"errors"

	"github.com/kuzane/devops/internal/store"
	"github.com/kuzane/devops/model"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type Users interface {
	Create(context.Context, *model.User) error
	Delete(context.Context, *model.User) error
	Update(context.Context, *model.User, ...string) error
	List(context.Context, *model.ListOptions) (*model.UserSet, error)
	Find(context.Context, *model.UserFindOptions) (*model.User, error)
	NameList(context.Context) ([]string, error)
}

type UsersImpl struct {
	db *store.DB
}

// NewUsers 创建用户服务
func NewUsers(db *store.DB) Users {
	return &UsersImpl{db: db}
}

func (u *UsersImpl) hashPassword(password string) (string, error) {
	if password == "" {
		return "", nil
	}
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashedPassword), nil
}

func (u *UsersImpl) verifyPassword(hashedPassword, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
}

func (u *UsersImpl) Create(ctx context.Context, user *model.User) error {
	return u.db.GetDB().Transaction(func(tx *gorm.DB) error {
		var count int64
		if err := tx.Model(&model.User{}).Where("username = ?", user.Username).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return errors.New("该用户已存在")
		}

		if err := tx.Model(&model.User{}).Where("email = ?", user.Email).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return errors.New("邮箱已存在")
		}

		hashedPassword, err := u.hashPassword(user.Password)
		if err != nil {
			return err
		}
		user.Password = hashedPassword

		return tx.WithContext(ctx).Create(&user).Error
	})
}

func (u *UsersImpl) Delete(ctx context.Context, user *model.User) error {
	return u.db.WithContext(ctx).Delete(&user).Error
}
func (u *UsersImpl) Find(ctx context.Context, options *model.UserFindOptions) (*model.User, error) {
	out := &model.User{}
	tx := u.db.WithContext(ctx)

	if options.ID != "" {
		if err := tx.Preload("Roles.Permissions").Where("id=?", options.ID).First(&out).Error; err != nil {
			return nil, err
		}
	}
	if options.Username != "" {
		if err := tx.Preload("Roles.Permissions").Where("username=?", options.Username).First(&out).Error; err != nil {
			return nil, err
		}
	}
	if options.Email != "" {
		if err := tx.Preload("Roles.Permissions").Where("email=?", options.Email).First(&out).Error; err != nil {
			return nil, err
		}
	}
	if options.Token != "" {
		if err := tx.Preload("Roles.Permissions").Where("token=?", options.Token).First(&out).Error; err != nil {
			return nil, err
		}
	}
	if options.ExternalID != "" && options.UserSource != "" {
		if err := tx.Preload("Roles.Permissions").Where("external_id=? AND user_source=?", options.ExternalID, options.UserSource).First(&out).Error; err != nil {
			return nil, err
		}
	}

	return out, nil
}

func (u *UsersImpl) List(ctx context.Context, options *model.ListOptions) (*model.UserSet, error) {
	var (
		users []*model.User
		total int64
		tx    = u.db.GetDB().WithContext(ctx).Model(&model.User{})
	)

	if options.Keyword != "" {
		tx = tx.Where("username LIKE ? OR nickname LIKE ? OR email LIKE ?",
			"%"+options.Keyword+"%", "%"+options.Keyword+"%", "%"+options.Keyword+"%")
	}

	if err := tx.Count(&total).Error; err != nil {
		return nil, err
	}

	if !options.All {
		offset := (options.Page - 1) * options.PerPage
		tx = tx.Offset(offset).Limit(options.PerPage)
	}

	err := tx.Preload("Roles").Find(&users).Error
	return &model.UserSet{Total: total, Items: users}, err
}

func (u *UsersImpl) Update(ctx context.Context, user *model.User, selectFields ...string) error {
	var (
		tx  = u.db.GetDB().Model(&user).WithContext(ctx)
		err error
	)

	needHashPassword := false
	if user.Password != "" {
		if len(selectFields) > 0 {
			for _, field := range selectFields {
				if field == "Password" {
					needHashPassword = true
					break
				}
			}
		} else {
			needHashPassword = true
		}
	}

	if needHashPassword {
		hashedPassword, err := u.hashPassword(user.Password)
		if err != nil {
			return err
		}
		user.Password = hashedPassword
	}

	if user.Roles != nil {
		if err := tx.Association("Roles").Replace(user.Roles); err != nil {
			return err
		}
	}

	if len(selectFields) > 0 {
		err = tx.Select(selectFields).Updates(user).Error
	} else {
		err = tx.Updates(user).Error
	}

	return err
}

func (u *UsersImpl) NameList(ctx context.Context) (data []string, err error) {
	err = u.db.GetDB().WithContext(ctx).Model(&model.User{}).Where("status=true").
		Select("username").Pluck("username", &data).Error

	return data, err
}
