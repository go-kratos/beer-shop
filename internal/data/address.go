package data

import (
	"context"
	"errors"

	"github.com/go-kratos/beer-shop/internal/biz"
	"gorm.io/gorm"
)

type AddressRepo struct{ data *Data }

func NewAddressRepo(data *Data) biz.AddressRepo { return &AddressRepo{data: data} }

func (r *AddressRepo) List(ctx context.Context, userID int64) ([]biz.Address, error) {
	var rows []AddressPO
	if err := r.data.db.WithContext(ctx).Where("user_id = ?", userID).Order("is_default DESC, id ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	items := make([]biz.Address, 0, len(rows))
	for i := range rows {
		items = append(items, *addressToDomain(&rows[i]))
	}
	return items, nil
}
func (r *AddressRepo) Create(ctx context.Context, userID int64, address *biz.Address) error {
	return r.data.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var count int64
		if err := tx.Model(&AddressPO{}).Where("user_id = ?", userID).Count(&count).Error; err != nil {
			return err
		}
		address.IsDefault = address.IsDefault || count == 0
		if address.IsDefault {
			if err := tx.Model(&AddressPO{}).Where("user_id = ?", userID).Update("is_default", false).Error; err != nil {
				return err
			}
		}
		po := &AddressPO{UserID: userID, Recipient: address.Recipient, Phone: address.Phone, Province: address.Province,
			City: address.City, Detail: address.Detail, PostalCode: address.PostalCode, IsDefault: address.IsDefault}
		if err := tx.Create(po).Error; err != nil {
			return err
		}
		address.ID = po.ID
		return nil
	})
}
func (r *AddressRepo) Update(ctx context.Context, userID int64, address *biz.Address) error {
	return r.data.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var existing AddressPO
		if err := tx.Where("id = ? AND user_id = ?", address.ID, userID).First(&existing).Error; errors.Is(err, gorm.ErrRecordNotFound) {
			return biz.ErrAddressNotFound
		} else if err != nil {
			return err
		}
		if address.IsDefault {
			if err := tx.Model(&AddressPO{}).Where("user_id = ?", userID).Update("is_default", false).Error; err != nil {
				return err
			}
		}
		values := map[string]any{"recipient": address.Recipient, "phone": address.Phone, "province": address.Province,
			"city": address.City, "detail": address.Detail, "postal_code": address.PostalCode, "is_default": address.IsDefault}
		return tx.Model(&AddressPO{}).Where("id = ? AND user_id = ?", address.ID, userID).Updates(values).Error
	})
}
func (r *AddressRepo) Delete(ctx context.Context, userID, id int64) error {
	return r.data.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var address AddressPO
		if err := tx.Where("id = ? AND user_id = ?", id, userID).First(&address).Error; errors.Is(err, gorm.ErrRecordNotFound) {
			return biz.ErrAddressNotFound
		} else if err != nil {
			return err
		}
		if err := tx.Delete(&AddressPO{}, id).Error; err != nil {
			return err
		}
		if address.IsDefault {
			var next AddressPO
			if err := tx.Where("user_id = ?", userID).Order("id ASC").First(&next).Error; err == nil {
				return tx.Model(&AddressPO{}).Where("id = ?", next.ID).Update("is_default", true).Error
			} else if !errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}
		}
		return nil
	})
}
func (r *AddressRepo) SetDefault(ctx context.Context, userID, id int64) (*biz.Address, error) {
	var result *biz.Address
	err := r.data.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var address AddressPO
		if err := tx.Where("id = ? AND user_id = ?", id, userID).First(&address).Error; errors.Is(err, gorm.ErrRecordNotFound) {
			return biz.ErrAddressNotFound
		} else if err != nil {
			return err
		}
		if err := tx.Model(&AddressPO{}).Where("user_id = ?", userID).Update("is_default", false).Error; err != nil {
			return err
		}
		if err := tx.Model(&AddressPO{}).Where("id = ?", id).Update("is_default", true).Error; err != nil {
			return err
		}
		address.IsDefault = true
		result = addressToDomain(&address)
		return nil
	})
	return result, err
}
