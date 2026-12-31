package biz

import (
	"context"
	"strings"
)

type AddressUsecase struct{ addresses AddressRepo }

func NewAddressUsecase(addresses AddressRepo) *AddressUsecase {
	return &AddressUsecase{addresses: addresses}
}

func validateAddress(address *Address) error {
	address.Recipient = strings.TrimSpace(address.Recipient)
	address.Phone = strings.TrimSpace(address.Phone)
	address.Province = strings.TrimSpace(address.Province)
	address.City = strings.TrimSpace(address.City)
	address.Detail = strings.TrimSpace(address.Detail)
	address.PostalCode = strings.TrimSpace(address.PostalCode)
	if address.Recipient == "" || address.Phone == "" || address.Province == "" || address.City == "" || address.Detail == "" {
		return InvalidInput("recipient, phone, province, city and detail are required")
	}
	if len([]rune(address.Recipient)) > 80 || len(address.Phone) > 32 || len([]rune(address.Detail)) > 300 || len(address.PostalCode) > 16 {
		return InvalidInput("address field is too long")
	}
	return nil
}

func (uc *AddressUsecase) List(ctx context.Context, userID int64) ([]Address, error) {
	items, err := uc.addresses.List(ctx, userID)
	if items == nil {
		items = []Address{}
	}
	return items, err
}
func (uc *AddressUsecase) Create(ctx context.Context, userID int64, address *Address) (*Address, error) {
	if err := validateAddress(address); err != nil {
		return nil, err
	}
	address.ID = 0
	if err := uc.addresses.Create(ctx, userID, address); err != nil {
		return nil, err
	}
	return address, nil
}
func (uc *AddressUsecase) Update(ctx context.Context, userID int64, address *Address) (*Address, error) {
	if address.ID <= 0 {
		return nil, ErrAddressNotFound
	}
	if err := validateAddress(address); err != nil {
		return nil, err
	}
	if err := uc.addresses.Update(ctx, userID, address); err != nil {
		return nil, err
	}
	return address, nil
}
func (uc *AddressUsecase) Delete(ctx context.Context, userID, id int64) error {
	if id <= 0 {
		return ErrAddressNotFound
	}
	return uc.addresses.Delete(ctx, userID, id)
}
func (uc *AddressUsecase) SetDefault(ctx context.Context, userID, id int64) (*Address, error) {
	if id <= 0 {
		return nil, ErrAddressNotFound
	}
	return uc.addresses.SetDefault(ctx, userID, id)
}
