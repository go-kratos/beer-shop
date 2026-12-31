package service

import (
	"context"

	v1 "github.com/go-kratos/beer-shop/api/beershop/v1"
	"github.com/go-kratos/beer-shop/internal/biz"
)

type CartService struct {
	v1.UnimplementedCartServiceServer
	carts *biz.CartUsecase
}

func NewCartService(carts *biz.CartUsecase) *CartService { return &CartService{carts: carts} }
func (s *CartService) GetCart(ctx context.Context, _ *v1.Empty) (*v1.Cart, error) {
	id, _, err := identity(ctx)
	if err != nil {
		return nil, err
	}
	cart, err := s.carts.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	return toCart(cart), nil
}
func (s *CartService) AddItem(ctx context.Context, request *v1.AddCartItemRequest) (*v1.Cart, error) {
	id, _, err := identity(ctx)
	if err != nil {
		return nil, err
	}
	cart, err := s.carts.Add(ctx, id, request.ProductId, request.Quantity)
	if err != nil {
		return nil, err
	}
	return toCart(cart), nil
}
func (s *CartService) UpdateItem(ctx context.Context, request *v1.UpdateCartItemRequest) (*v1.Cart, error) {
	id, _, err := identity(ctx)
	if err != nil {
		return nil, err
	}
	cart, err := s.carts.Set(ctx, id, request.ProductId, request.Quantity)
	if err != nil {
		return nil, err
	}
	return toCart(cart), nil
}
func (s *CartService) DeleteItem(ctx context.Context, request *v1.CartProductRequest) (*v1.Cart, error) {
	id, _, err := identity(ctx)
	if err != nil {
		return nil, err
	}
	cart, err := s.carts.Delete(ctx, id, request.ProductId)
	if err != nil {
		return nil, err
	}
	return toCart(cart), nil
}
func (s *CartService) ClearCart(ctx context.Context, _ *v1.Empty) (*v1.Cart, error) {
	id, _, err := identity(ctx)
	if err != nil {
		return nil, err
	}
	cart, err := s.carts.Clear(ctx, id)
	if err != nil {
		return nil, err
	}
	return toCart(cart), nil
}

type AddressService struct {
	v1.UnimplementedAddressServiceServer
	addresses *biz.AddressUsecase
}

func NewAddressService(addresses *biz.AddressUsecase) *AddressService {
	return &AddressService{addresses: addresses}
}
func addressFromCreate(request *v1.CreateAddressRequest) *biz.Address {
	return &biz.Address{Recipient: request.Recipient, Phone: request.Phone, Province: request.Province, City: request.City,
		Detail: request.Detail, PostalCode: request.PostalCode, IsDefault: request.IsDefault}
}
func (s *AddressService) ListAddresses(ctx context.Context, _ *v1.Empty) (*v1.ListAddressesReply, error) {
	id, _, err := identity(ctx)
	if err != nil {
		return nil, err
	}
	addresses, err := s.addresses.List(ctx, id)
	if err != nil {
		return nil, err
	}
	items := make([]*v1.Address, 0, len(addresses))
	for i := range addresses {
		items = append(items, toAddress(&addresses[i]))
	}
	return &v1.ListAddressesReply{Items: items}, nil
}
func (s *AddressService) CreateAddress(ctx context.Context, request *v1.CreateAddressRequest) (*v1.AddressReply, error) {
	id, _, err := identity(ctx)
	if err != nil {
		return nil, err
	}
	address, err := s.addresses.Create(ctx, id, addressFromCreate(request))
	if err != nil {
		return nil, err
	}
	return &v1.AddressReply{Address: toAddress(address)}, nil
}
func (s *AddressService) UpdateAddress(ctx context.Context, request *v1.UpdateAddressRequest) (*v1.AddressReply, error) {
	id, _, err := identity(ctx)
	if err != nil {
		return nil, err
	}
	address := &biz.Address{ID: request.Id, Recipient: request.Recipient, Phone: request.Phone, Province: request.Province,
		City: request.City, Detail: request.Detail, PostalCode: request.PostalCode, IsDefault: request.IsDefault}
	address, err = s.addresses.Update(ctx, id, address)
	if err != nil {
		return nil, err
	}
	return &v1.AddressReply{Address: toAddress(address)}, nil
}
func (s *AddressService) DeleteAddress(ctx context.Context, request *v1.AddressRequest) (*v1.Empty, error) {
	id, _, err := identity(ctx)
	if err != nil {
		return nil, err
	}
	if err := s.addresses.Delete(ctx, id, request.Id); err != nil {
		return nil, err
	}
	return &v1.Empty{}, nil
}
func (s *AddressService) SetDefault(ctx context.Context, request *v1.AddressRequest) (*v1.AddressReply, error) {
	id, _, err := identity(ctx)
	if err != nil {
		return nil, err
	}
	address, err := s.addresses.SetDefault(ctx, id, request.Id)
	if err != nil {
		return nil, err
	}
	return &v1.AddressReply{Address: toAddress(address)}, nil
}
