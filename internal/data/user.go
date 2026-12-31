package data

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/go-kratos/beer-shop/internal/biz"
	"gorm.io/gorm"
)

type UserRepo struct{ data *Data }

func NewUserRepo(data *Data) biz.UserRepo { return &UserRepo{data: data} }

func (r *UserRepo) Create(ctx context.Context, user *biz.User) error {
	po := &UserPO{Email: biz.NormalizeEmail(user.Email), Name: user.Name, Role: user.Role, Active: user.Active, PasswordHash: user.PasswordHash}
	err := r.data.db.WithContext(ctx).Create(po).Error
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return biz.ErrEmailExists
	}
	if err != nil {
		return err
	}
	user.ID, user.CreatedAt = po.ID, po.CreatedAt
	return nil
}
func (r *UserRepo) GetByEmail(ctx context.Context, email string) (*biz.User, error) {
	var po UserPO
	err := r.data.db.WithContext(ctx).Where("email = ?", biz.NormalizeEmail(email)).First(&po).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, biz.ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}
	return userToDomain(&po), nil
}
func (r *UserRepo) GetByID(ctx context.Context, id int64) (*biz.User, error) {
	var po UserPO
	err := r.data.db.WithContext(ctx).First(&po, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, biz.ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}
	return userToDomain(&po), nil
}
func (r *UserRepo) List(ctx context.Context, page biz.Pagination, search string) (*biz.UserList, error) {
	query := r.data.db.WithContext(ctx).Model(&UserPO{})
	if search != "" {
		like := fmt.Sprintf("%%%s%%", strings.ToLower(search))
		query = query.Where("LOWER(email) LIKE ? OR LOWER(name) LIKE ?", like, like)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}
	var rows []UserPO
	if err := query.Order("id ASC").Offset(page.Offset()).Limit(int(page.PageSize)).Find(&rows).Error; err != nil {
		return nil, err
	}
	items := make([]biz.User, 0, len(rows))
	for i := range rows {
		item := userToDomain(&rows[i])
		item.PasswordHash = ""
		items = append(items, *item)
	}
	return &biz.UserList{Items: items, Total: total, Pagination: page}, nil
}
func (r *UserRepo) SetActive(ctx context.Context, id int64, active bool) (*biz.User, error) {
	result := r.data.db.WithContext(ctx).Model(&UserPO{}).Where("id = ?", id).Update("active", active)
	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected == 0 {
		return nil, biz.ErrUserNotFound
	}
	return r.GetByID(ctx, id)
}
