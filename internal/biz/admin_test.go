package biz

import (
	"context"
	"errors"
	"testing"
)

func TestAdminCannotDeactivateSelf(t *testing.T) {
	users := newMemoryUsers()
	admin := &User{Email: "admin@beer.shop", Name: "admin", Role: RoleAdmin, Active: true}
	if err := users.Create(context.Background(), admin); err != nil {
		t.Fatal(err)
	}
	uc := NewAdminUsecase(nil, users, nil)
	if _, err := uc.SetUserActive(context.Background(), admin.ID, admin.ID, false); !errors.Is(err, ErrSelfDisable) {
		t.Fatalf("self disable error = %v", err)
	}
	if !users.byID[admin.ID].Active {
		t.Fatal("self deactivation changed stored user")
	}
}
