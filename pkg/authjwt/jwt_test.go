package authjwt

import (
	"testing"
	"time"

	"github.com/go-kratos/beer-shop/internal/biz"
	"github.com/go-kratos/beer-shop/internal/conf"
	jwt "github.com/golang-jwt/jwt/v5"
	"google.golang.org/protobuf/types/known/durationpb"
)

func TestIssueContainsRequiredClaimsAndValidates(t *testing.T) {
	manager, err := NewManager(&conf.Auth{Jwt: &conf.Auth_JWT{Secret: "test-secret-at-least-16", Issuer: "beer-test", Audience: "beer-client", ExpiresIn: durationpb.New(time.Hour)}})
	if err != nil {
		t.Fatal(err)
	}
	token, expires, err := manager.Issue(&biz.User{ID: 42, Role: biz.RoleAdmin})
	if err != nil || expires != 3600 {
		t.Fatalf("Issue() expires=%d err=%v", expires, err)
	}
	claims := &Claims{}
	parsed, err := jwt.ParseWithClaims(token, claims, manager.KeyFunc, manager.ParserOptions()...)
	if err != nil || !parsed.Valid {
		t.Fatalf("token validation = %v", err)
	}
	if claims.Subject != "42" || claims.Role != biz.RoleAdmin || claims.Issuer != "beer-test" || len(claims.Audience) != 1 || claims.Audience[0] != "beer-client" || claims.ExpiresAt == nil {
		t.Fatalf("claims = %+v", claims)
	}
	if _, err := jwt.ParseWithClaims(token, &Claims{}, manager.KeyFunc, jwt.WithValidMethods([]string{"HS256"}), jwt.WithIssuer("wrong"), jwt.WithAudience("beer-client")); err == nil {
		t.Fatal("wrong issuer must be rejected")
	}
}
