package data

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/go-kratos/beer-shop/internal/biz"
	"gorm.io/gorm"
)

type ProductRepo struct{ data *Data }

func NewProductRepo(data *Data) biz.ProductRepo { return &ProductRepo{data: data} }

func (r *ProductRepo) List(ctx context.Context, filter biz.ProductFilter) (*biz.ProductList, error) {
	query := r.data.db.WithContext(ctx).Model(&ProductPO{})
	if !filter.IncludeInactive {
		query = query.Where("status = ?", biz.ProductActive)
	}
	if filter.Style != "" {
		query = query.Where("style = ?", filter.Style)
	}
	if filter.Featured != nil {
		query = query.Where("featured = ?", *filter.Featured)
	}
	if filter.Search != "" {
		like := fmt.Sprintf("%%%s%%", strings.ToLower(strings.TrimSpace(filter.Search)))
		query = query.Where("LOWER(name) LIKE ? OR LOWER(sku) LIKE ? OR LOWER(subtitle) LIKE ? OR LOWER(description) LIKE ?", like, like, like, like)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}
	switch filter.Sort {
	case "price_asc":
		query = query.Order("price_cents ASC, id ASC")
	case "price_desc":
		query = query.Order("price_cents DESC, id ASC")
	case "rating":
		query = query.Order("rating DESC, id ASC")
	case "newest":
		query = query.Order("created_at DESC, id DESC")
	default:
		query = query.Order("featured DESC, rating DESC, id ASC")
	}
	var rows []ProductPO
	if err := query.Offset(filter.Pagination.Offset()).Limit(int(filter.Pagination.PageSize)).Find(&rows).Error; err != nil {
		return nil, err
	}
	items := make([]biz.Product, 0, len(rows))
	for i := range rows {
		items = append(items, *productToDomain(&rows[i]))
	}
	return &biz.ProductList{Items: items, Total: total, Pagination: filter.Pagination}, nil
}

func (r *ProductRepo) GetActive(ctx context.Context, id int64) (*biz.Product, error) {
	if product, ok := r.data.cachedProduct(ctx, id); ok {
		return product, nil
	}
	var po ProductPO
	err := r.data.db.WithContext(ctx).Where("id = ? AND status = ?", id, biz.ProductActive).First(&po).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, biz.ErrProductNotFound
	}
	if err != nil {
		return nil, err
	}
	product := productToDomain(&po)
	r.data.cacheProduct(ctx, product)
	return product, nil
}
func (r *ProductRepo) GetAdmin(ctx context.Context, id int64) (*biz.Product, error) {
	var po ProductPO
	err := r.data.db.WithContext(ctx).First(&po, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, biz.ErrProductNotFound
	}
	if err != nil {
		return nil, err
	}
	return productToDomain(&po), nil
}
func (r *ProductRepo) Styles(ctx context.Context) ([]string, error) {
	styles := []string{}
	err := r.data.db.WithContext(ctx).Model(&ProductPO{}).Where("status = ?", biz.ProductActive).
		Distinct().Order("style ASC").Pluck("style", &styles).Error
	if styles == nil {
		styles = []string{}
	}
	return styles, err
}
func (r *ProductRepo) Create(ctx context.Context, product *biz.Product) error {
	po := productFromDomain(product)
	err := r.data.db.WithContext(ctx).Create(po).Error
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return biz.DuplicateProduct()
	}
	if err != nil {
		return err
	}
	*product = *productToDomain(po)
	return nil
}
func (r *ProductRepo) Update(ctx context.Context, product *biz.Product) error {
	po := productFromDomain(product)
	values := map[string]any{"sku": po.SKU, "name": po.Name, "slug": po.Slug, "subtitle": po.Subtitle,
		"description": po.Description, "story": po.Story, "style": po.Style, "origin": po.Origin, "abv": po.ABV,
		"ibu": po.IBU, "volume_ml": po.VolumeML, "price_cents": po.PriceCents,
		"compare_at_price_cents": po.CompareAtPriceCents, "stock": po.Stock, "image_url": po.ImageURL,
		"gallery_json": po.GalleryJSON, "featured": po.Featured, "status": po.Status, "rating": po.Rating, "updated_at": time.Now()}
	result := r.data.db.WithContext(ctx).Model(&ProductPO{}).Where("id = ?", product.ID).Updates(values)
	if errors.Is(result.Error, gorm.ErrDuplicatedKey) {
		return biz.DuplicateProduct()
	}
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return biz.ErrProductNotFound
	}
	r.data.invalidateProduct(ctx, product.ID)
	updated, err := r.GetAdmin(ctx, product.ID)
	if err == nil {
		*product = *updated
	}
	return err
}
func (r *ProductRepo) Archive(ctx context.Context, id int64) error {
	result := r.data.db.WithContext(ctx).Model(&ProductPO{}).Where("id = ?", id).Updates(map[string]any{"status": biz.ProductArchived, "featured": false, "updated_at": time.Now()})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return biz.ErrProductNotFound
	}
	r.data.invalidateProduct(ctx, id)
	return nil
}
