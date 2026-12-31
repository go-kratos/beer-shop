package biz

import (
	"context"
	"errors"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

type memoryUsers struct {
	byID   map[int64]*User
	nextID int64
}

func newMemoryUsers() *memoryUsers { return &memoryUsers{byID: map[int64]*User{}, nextID: 1} }
func cloneUser(user *User) *User   { copy := *user; return &copy }
func (r *memoryUsers) Create(_ context.Context, user *User) error {
	for _, existing := range r.byID {
		if existing.Email == user.Email {
			return ErrEmailExists
		}
	}
	user.ID = r.nextID
	r.nextID++
	r.byID[user.ID] = cloneUser(user)
	return nil
}
func (r *memoryUsers) GetByEmail(_ context.Context, email string) (*User, error) {
	for _, user := range r.byID {
		if user.Email == NormalizeEmail(email) {
			return cloneUser(user), nil
		}
	}
	return nil, ErrUserNotFound
}
func (r *memoryUsers) GetByID(_ context.Context, id int64) (*User, error) {
	if user := r.byID[id]; user != nil {
		return cloneUser(user), nil
	}
	return nil, ErrUserNotFound
}
func (r *memoryUsers) List(context.Context, Pagination, string) (*UserList, error) {
	return &UserList{Items: []User{}}, nil
}
func (r *memoryUsers) SetActive(_ context.Context, id int64, active bool) (*User, error) {
	user := r.byID[id]
	if user == nil {
		return nil, ErrUserNotFound
	}
	user.Active = active
	return cloneUser(user), nil
}

type stubLimiter struct {
	allowed bool
	err     error
}

func (l stubLimiter) Allow(context.Context, string) (bool, error) { return l.allowed, l.err }

func TestRegisterAndLogin(t *testing.T) {
	repo := newMemoryUsers()
	uc := NewAuthUsecase(repo, stubLimiter{allowed: true})
	user, err := uc.Register(context.Background(), " Demo@Beer.Shop ", "Demo123!", " 演示用户 ")
	if err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	if user.Email != "demo@beer.shop" || user.Name != "演示用户" || user.Role != RoleCustomer || !user.Active {
		t.Fatalf("unexpected registered user: %+v", user)
	}
	if user.PasswordHash == "Demo123!" || bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte("Demo123!")) != nil {
		t.Fatal("password is not bcrypt hashed")
	}
	if _, err := uc.Register(context.Background(), "DEMO@beer.shop", "Another123!", "duplicate"); !errors.Is(err, ErrEmailExists) {
		t.Fatalf("duplicate error = %v", err)
	}
	loggedIn, err := uc.Login(context.Background(), "DEMO@BEER.SHOP", "Demo123!")
	if err != nil || loggedIn.ID != user.ID {
		t.Fatalf("Login() = %+v, %v", loggedIn, err)
	}
	if _, err := uc.Login(context.Background(), user.Email, "wrong-password"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("wrong password error = %v", err)
	}
	if _, err := uc.Login(context.Background(), "missing@beer.shop", "Demo123!"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("missing user error = %v", err)
	}
	_, _ = repo.SetActive(context.Background(), user.ID, false)
	if _, err := uc.Login(context.Background(), user.Email, "Demo123!"); !errors.Is(err, ErrInactiveUser) {
		t.Fatalf("inactive login error = %v", err)
	}
}

func TestAuthValidationAndRateLimit(t *testing.T) {
	uc := NewAuthUsecase(newMemoryUsers(), stubLimiter{allowed: false})
	invalidInputs := []struct{ email, password, name string }{
		{"not-an-email", "Demo123!", "name"}, {"demo@beer.shop", "short", "name"},
		{"demo@beer.shop", strings.Repeat("x", 73), "name"}, {"demo@beer.shop", "Demo123!", ""},
	}
	for _, input := range invalidInputs {
		if _, err := uc.Register(context.Background(), input.email, input.password, input.name); err == nil {
			t.Errorf("Register(%q) should fail", input.email)
		}
	}
	if _, err := uc.Login(context.Background(), "demo@beer.shop", "Demo123!"); !errors.Is(err, ErrTooManyAttempts) {
		t.Fatalf("rate limit error = %v", err)
	}
	// Optional limiter failures fail open and must not block core authentication.
	repo := newMemoryUsers()
	failing := NewAuthUsecase(repo, stubLimiter{allowed: false, err: errors.New("redis down")})
	if _, err := failing.Register(context.Background(), "demo@beer.shop", "Demo123!", "demo"); err != nil {
		t.Fatal(err)
	}
	if _, err := failing.Login(context.Background(), "demo@beer.shop", "Demo123!"); err != nil {
		t.Fatalf("Redis failure blocked login: %v", err)
	}
}
