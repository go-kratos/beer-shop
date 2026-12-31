package data

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"time"

	"github.com/go-kratos/beer-shop/internal/biz"
	"github.com/redis/go-redis/v9"
)

const productCacheTTL = time.Minute

func productCacheKey(id int64) string { return fmt.Sprintf("catalog:product:%d", id) }

func (d *Data) cachedProduct(ctx context.Context, id int64) (*biz.Product, bool) {
	if d.redis == nil {
		return nil, false
	}
	payload, err := d.redis.Get(ctx, productCacheKey(id)).Bytes()
	if err != nil {
		return nil, false
	}
	var product biz.Product
	if json.Unmarshal(payload, &product) != nil || product.Status != biz.ProductActive {
		return nil, false
	}
	if product.GalleryURLs == nil {
		product.GalleryURLs = []string{}
	}
	return &product, true
}
func (d *Data) cacheProduct(ctx context.Context, product *biz.Product) {
	if d.redis == nil || product.Status != biz.ProductActive {
		return
	}
	payload, err := json.Marshal(product)
	if err != nil {
		return
	}
	_ = d.redis.Set(ctx, productCacheKey(product.ID), payload, productCacheTTL).Err()
}
func (d *Data) invalidateProduct(ctx context.Context, ids ...int64) {
	if d.redis == nil || len(ids) == 0 {
		return
	}
	keys := make([]string, 0, len(ids))
	for _, id := range ids {
		keys = append(keys, productCacheKey(id))
	}
	_ = d.redis.Del(ctx, keys...).Err()
}

type RedisLoginLimiter struct{ data *Data }

func NewLoginLimiter(data *Data) biz.LoginLimiter { return &RedisLoginLimiter{data: data} }
func (l *RedisLoginLimiter) Allow(ctx context.Context, email string) (bool, error) {
	if l.data.redis == nil {
		return true, nil
	}
	digest := sha256.Sum256([]byte(biz.NormalizeEmail(email)))
	key := fmt.Sprintf("auth:login:%x", digest[:16])
	count, err := l.data.redis.Incr(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return true, nil
		}
		return true, nil // Redis is deliberately fail-open for core login.
	}
	if err := l.data.redis.Expire(ctx, key, time.Minute).Err(); err != nil {
		_ = l.data.redis.Del(ctx, key).Err()
		return true, nil
	}
	return count <= 10, nil
}
