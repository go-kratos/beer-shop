package data

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/go-kratos/beer-shop/internal/biz"
	"github.com/go-kratos/beer-shop/internal/conf"
	"github.com/google/wire"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

var ProviderSet = wire.NewSet(NewData, NewUserRepo, NewProductRepo, NewCartRepo, NewAddressRepo, NewOrderRepo, NewDashboardRepo, NewLoginLimiter)

type Data struct {
	db     *gorm.DB
	redis  *redis.Client
	logger *slog.Logger
}

type redisLogAdapter struct{ logger *slog.Logger }

func (l redisLogAdapter) Printf(ctx context.Context, format string, args ...interface{}) {
	l.logger.WarnContext(ctx, "Redis client", "message", fmt.Sprintf(format, args...))
}

func NewData(database *conf.Database, redisConf *conf.Redis, seed *conf.Seed, logger *slog.Logger) (*Data, func(), error) {
	if database.GetSource() == "" {
		return nil, nil, errors.New("database.source is required")
	}
	wait := database.GetStartupTimeout().AsDuration()
	if wait <= 0 {
		wait = 30 * time.Second
	}
	deadline := time.Now().Add(wait)
	var db *gorm.DB
	for {
		var err error
		db, err = gorm.Open(postgres.Open(database.GetSource()), &gorm.Config{TranslateError: true, Logger: gormlogger.Default.LogMode(gormlogger.Silent)})
		if err == nil {
			sqlDB, sqlErr := db.DB()
			if sqlErr == nil {
				sqlErr = sqlDB.Ping()
			}
			if sqlErr == nil {
				break
			}
			err = sqlErr
		}
		if time.Now().After(deadline) {
			return nil, nil, fmt.Errorf("database not ready after %s: %w", wait, err)
		}
		if db != nil {
			if sqlDB, dbErr := db.DB(); dbErr == nil {
				_ = sqlDB.Close()
			}
		}
		logger.Warn("database not ready; retrying", "retry_in", "1s", "error", err)
		time.Sleep(time.Second)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, nil, err
	}
	sqlDB.SetMaxOpenConns(int(database.GetMaxOpenConns()))
	sqlDB.SetMaxIdleConns(int(database.GetMaxIdleConns()))
	sqlDB.SetConnMaxIdleTime(5 * time.Minute)
	d := &Data{db: db, logger: logger}
	if redisConf.GetEnabled() && redisConf.GetAddress() != "" {
		redis.SetLogger(redisLogAdapter{logger: logger})
		d.redis = redis.NewClient(&redis.Options{Addr: redisConf.GetAddress(), Password: redisConf.GetPassword(), DB: int(redisConf.GetDb()),
			MaxRetries: -1, DialTimeout: 500 * time.Millisecond, ReadTimeout: 300 * time.Millisecond, WriteTimeout: 300 * time.Millisecond})
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		pingErr := d.redis.Ping(ctx).Err()
		cancel()
		if pingErr != nil {
			logger.Warn("Redis unavailable; continuing without optional cache and rate limiting", "error", pingErr)
			_ = d.redis.Close()
			d.redis = nil
		}
	}
	if err := d.Migrate(context.Background()); err != nil {
		if d.redis != nil {
			_ = d.redis.Close()
		}
		sqlDB.Close()
		return nil, nil, fmt.Errorf("auto migrate: %w", err)
	}
	if err := d.Seed(context.Background(), seed); err != nil {
		if d.redis != nil {
			_ = d.redis.Close()
		}
		sqlDB.Close()
		return nil, nil, fmt.Errorf("seed database: %w", err)
	}
	cleanup := func() {
		if d.redis != nil {
			_ = d.redis.Close()
		}
		_ = sqlDB.Close()
	}
	logger.Info("database initialized", "dialect", db.Dialector.Name(), "redis_enabled", d.redis != nil)
	return d, cleanup, nil
}

func (d *Data) Migrate(ctx context.Context) error {
	return d.db.WithContext(ctx).AutoMigrate(&UserPO{}, &ProductPO{}, &CartItemPO{}, &AddressPO{}, &OrderPO{}, &OrderItemPO{})
}

func (d *Data) Ready(ctx context.Context) error {
	sqlDB, err := d.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.PingContext(ctx)
}

func (d *Data) Seed(ctx context.Context, config *conf.Seed) error {
	if config == nil {
		return errors.New("seed configuration is required")
	}
	accounts := []struct {
		account *conf.Seed_Account
		role    string
	}{{config.GetAdmin(), biz.RoleAdmin}, {config.GetDemo(), biz.RoleCustomer}}
	for _, entry := range accounts {
		account := entry.account
		if account == nil || account.GetEmail() == "" || account.GetPassword() == "" {
			return errors.New("seed accounts require email and password")
		}
		if len([]byte(account.GetPassword())) < 8 || len([]byte(account.GetPassword())) > 72 {
			return errors.New("seed passwords must be 8-72 bytes")
		}
		email := biz.NormalizeEmail(account.GetEmail())
		var existing UserPO
		err := d.db.WithContext(ctx).Where("email = ?", email).First(&existing).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			hash, hashErr := bcrypt.GenerateFromPassword([]byte(account.GetPassword()), bcrypt.DefaultCost)
			if hashErr != nil {
				return hashErr
			}
			name := account.GetName()
			if name == "" {
				name = email
			}
			if err = d.db.WithContext(ctx).Create(&UserPO{Email: email, Name: name, Role: entry.role, Active: true, PasswordHash: string(hash)}).Error; err != nil {
				return err
			}
			continue
		}
		if err != nil {
			return err
		}
		updates := map[string]any{"name": account.GetName(), "role": entry.role, "active": true}
		if bcrypt.CompareHashAndPassword([]byte(existing.PasswordHash), []byte(account.GetPassword())) != nil {
			hash, hashErr := bcrypt.GenerateFromPassword([]byte(account.GetPassword()), bcrypt.DefaultCost)
			if hashErr != nil {
				return hashErr
			}
			updates["password_hash"] = string(hash)
		}
		if err := d.db.WithContext(ctx).Model(&UserPO{}).Where("id = ?", existing.ID).Updates(updates).Error; err != nil {
			return err
		}
	}
	for _, product := range seedProducts() {
		var count int64
		if err := d.db.WithContext(ctx).Model(&ProductPO{}).Where("sku = ?", product.SKU).Count(&count).Error; err != nil {
			return err
		}
		if count == 0 {
			if err := d.db.WithContext(ctx).Create(productFromDomain(product)).Error; err != nil {
				return err
			}
		}
	}
	return nil
}
