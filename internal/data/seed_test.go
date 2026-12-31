package data

import (
	"context"
	"testing"

	"github.com/go-kratos/beer-shop/internal/conf"
	"golang.org/x/crypto/bcrypt"
)

func TestSeedIsIdempotentAndAppliesPasswordOverrides(t *testing.T) {
	data := newTestData(t)
	config := &conf.Seed{Admin: &conf.Seed_Account{Email: "Admin@Beer.Shop", Password: "Admin123!", Name: "管理员"},
		Demo: &conf.Seed_Account{Email: "Demo@Beer.Shop", Password: "Demo123!", Name: "演示用户"}}
	for i := 0; i < 2; i++ {
		if err := data.Seed(context.Background(), config); err != nil {
			t.Fatalf("Seed() run %d: %v", i+1, err)
		}
	}
	var products, users int64
	if err := data.db.Model(&ProductPO{}).Count(&products).Error; err != nil {
		t.Fatal(err)
	}
	if err := data.db.Model(&UserPO{}).Count(&users).Error; err != nil {
		t.Fatal(err)
	}
	if products != 8 || users != 2 {
		t.Fatalf("idempotent seed counts products=%d users=%d", products, users)
	}
	config.Admin.Password = "NewAdmin123!"
	if err := data.Seed(context.Background(), config); err != nil {
		t.Fatal(err)
	}
	admin, err := NewUserRepo(data).GetByEmail(context.Background(), "admin@beer.shop")
	if err != nil {
		t.Fatal(err)
	}
	if admin.Role != "ADMIN" || bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte("NewAdmin123!")) != nil {
		t.Fatal("seed password override was not applied")
	}
	if err := data.db.Model(&ProductPO{}).Count(&products).Error; err != nil {
		t.Fatal(err)
	}
	if err := data.db.Model(&UserPO{}).Count(&users).Error; err != nil {
		t.Fatal(err)
	}
	if products != 8 || users != 2 {
		t.Fatalf("third seed duplicated rows products=%d users=%d", products, users)
	}
}
