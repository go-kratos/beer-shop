package biz

import (
	"context"
	"net/url"
	"strings"
)

type CatalogUsecase struct{ products ProductRepo }

func NewCatalogUsecase(products ProductRepo) *CatalogUsecase {
	return &CatalogUsecase{products: products}
}

func (uc *CatalogUsecase) List(ctx context.Context, filter ProductFilter) (*ProductList, error) {
	filter.Pagination = NormalizePage(filter.Pagination.Page, filter.Pagination.PageSize)
	filter.Search = strings.TrimSpace(filter.Search)
	filter.Style = strings.TrimSpace(filter.Style)
	if filter.Sort == "" {
		filter.Sort = "featured"
	}
	switch filter.Sort {
	case "featured", "newest", "price_asc", "price_desc", "rating":
	default:
		return nil, InvalidInput("unsupported product sort")
	}
	return uc.products.List(ctx, filter)
}

func (uc *CatalogUsecase) Get(ctx context.Context, id int64) (*Product, error) {
	if id <= 0 {
		return nil, ErrProductNotFound
	}
	return uc.products.GetActive(ctx, id)
}

func (uc *CatalogUsecase) Styles(ctx context.Context) ([]string, error) {
	styles, err := uc.products.Styles(ctx)
	if styles == nil {
		styles = []string{}
	}
	return styles, err
}

func validateProduct(input *ProductInput) error {
	input.SKU = strings.ToUpper(strings.TrimSpace(input.SKU))
	input.Name = strings.TrimSpace(input.Name)
	input.Slug = strings.ToLower(strings.TrimSpace(input.Slug))
	input.Style = strings.TrimSpace(input.Style)
	input.Status = strings.ToUpper(strings.TrimSpace(input.Status))
	if input.SKU == "" || input.Name == "" || input.Slug == "" || input.Style == "" {
		return InvalidInput("sku, name, slug and style are required")
	}
	if input.PriceCents < 0 || input.CompareAtPriceCents < 0 || input.Stock < 0 {
		return InvalidInput("prices and stock must not be negative")
	}
	if input.VolumeML <= 0 || input.IBU < 0 || input.ABV < 0 || input.ABV > 100 || input.Rating < 0 || input.Rating > 5 {
		return InvalidInput("invalid product measurements or rating")
	}
	switch input.Status {
	case ProductActive, ProductDraft, ProductArchived:
	default:
		return InvalidInput("invalid product status")
	}
	if input.ImageURL != "" {
		parsed, err := url.ParseRequestURI(input.ImageURL)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") {
			return InvalidInput("imageUrl must be an HTTP(S) URL")
		}
	}
	for _, raw := range input.GalleryURLs {
		parsed, err := url.ParseRequestURI(raw)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") {
			return InvalidInput("gallery URL %q is invalid", raw)
		}
	}
	if len(input.Description) == 0 || len(input.Story) == 0 {
		return InvalidInput("description and story are required")
	}
	if len(input.SKU) > 80 || len(input.Slug) > 120 {
		return InvalidInput("sku or slug is too long")
	}
	return nil
}

func productFromInput(input ProductInput) *Product {
	return &Product{SKU: input.SKU, Name: input.Name, Slug: input.Slug, Subtitle: strings.TrimSpace(input.Subtitle),
		Description: strings.TrimSpace(input.Description), Story: strings.TrimSpace(input.Story), Style: input.Style,
		Origin: strings.TrimSpace(input.Origin), ABV: input.ABV, IBU: input.IBU, VolumeML: input.VolumeML,
		PriceCents: input.PriceCents, CompareAtPriceCents: input.CompareAtPriceCents, Stock: input.Stock,
		ImageURL: strings.TrimSpace(input.ImageURL), GalleryURLs: append([]string{}, input.GalleryURLs...),
		Featured: input.Featured, Status: input.Status, Rating: input.Rating}
}
