package authjwt

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/go-kratos/beer-shop/internal/biz"
	"github.com/go-kratos/beer-shop/internal/conf"
	jwtmiddleware "github.com/go-kratos/kratos/contrib/middleware/jwt/v3"
	jwt "github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type Claims struct {
	Role string `json:"role"`
	jwt.RegisteredClaims
}

type Manager struct {
	secret   []byte
	issuer   string
	audience string
	ttl      time.Duration
}

func NewManager(config *conf.Auth) (*Manager, error) {
	if config == nil || config.GetJwt() == nil {
		return nil, errors.New("auth.jwt configuration is required")
	}
	if len(config.GetJwt().GetSecret()) < 16 {
		return nil, errors.New("auth.jwt.secret must contain at least 16 characters")
	}
	if config.GetJwt().GetIssuer() == "" || config.GetJwt().GetAudience() == "" {
		return nil, errors.New("auth.jwt issuer and audience are required")
	}
	ttl := config.GetJwt().GetExpiresIn().AsDuration()
	if ttl <= 0 {
		ttl = 24 * time.Hour
	}
	return &Manager{secret: []byte(config.GetJwt().GetSecret()), issuer: config.GetJwt().GetIssuer(), audience: config.GetJwt().GetAudience(), ttl: ttl}, nil
}

func (m *Manager) Issue(user *biz.User) (string, int64, error) {
	now := time.Now()
	claims := &Claims{Role: user.Role, RegisteredClaims: jwt.RegisteredClaims{ID: uuid.NewString(), Subject: strconv.FormatInt(user.ID, 10),
		Issuer: m.issuer, Audience: jwt.ClaimStrings{m.audience}, IssuedAt: jwt.NewNumericDate(now),
		NotBefore: jwt.NewNumericDate(now.Add(-5 * time.Second)), ExpiresAt: jwt.NewNumericDate(now.Add(m.ttl))}}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(m.secret)
	return token, int64(m.ttl.Seconds()), err
}

func (m *Manager) KeyFunc(token *jwt.Token) (any, error) {
	if token.Method != jwt.SigningMethodHS256 {
		return nil, errors.New("unexpected JWT signing method")
	}
	return m.secret, nil
}
func (m *Manager) ClaimsFactory() jwt.Claims { return &Claims{} }
func (m *Manager) ParserOptions() []jwt.ParserOption {
	return []jwt.ParserOption{jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), jwt.WithIssuer(m.issuer),
		jwt.WithAudience(m.audience), jwt.WithExpirationRequired(), jwt.WithLeeway(5 * time.Second)}
}

func Identity(ctx context.Context) (int64, string, bool) {
	raw, ok := jwtmiddleware.FromContext(ctx)
	if !ok {
		return 0, "", false
	}
	claims, ok := raw.(*Claims)
	if !ok || (claims.Role != biz.RoleCustomer && claims.Role != biz.RoleAdmin) {
		return 0, "", false
	}
	id, err := strconv.ParseInt(claims.Subject, 10, 64)
	if err != nil || id <= 0 {
		return 0, "", false
	}
	return id, claims.Role, true
}
