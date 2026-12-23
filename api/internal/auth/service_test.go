package auth

import (
	"errors"
	"testing"
	"time"

	"book_boy/api/internal/platform/httpapi"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type fakeRepo struct {
	users      map[int]*User
	byEmail    map[string]*User
	nextID     int
	getByEmail func(string) (*User, error)
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{
		users:   make(map[int]*User),
		byEmail: make(map[string]*User),
		nextID:  1,
	}
}

func (r *fakeRepo) GetByID(id int) (*User, error) {
	return r.users[id], nil
}

func (r *fakeRepo) GetByEmail(email string) (*User, error) {
	if r.getByEmail != nil {
		return r.getByEmail(email)
	}
	return r.byEmail[email], nil
}

func (r *fakeRepo) Create(u *User) (int, error) {
	id := r.nextID
	r.nextID++
	cp := *u
	cp.ID = id
	r.users[id] = &cp
	r.byEmail[cp.Email] = &cp
	return id, nil
}

func TestRegisterAndLogin(t *testing.T) {
	repo := newFakeRepo()
	svc := NewService(repo, "test-secret")

	resp, err := svc.Register(&RegisterRequest{
		Username: "alice",
		Email:    "Alice@Example.com",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("Register failed: %v", err)
	}
	if resp.Token == "" || resp.User.ID == 0 || resp.User.Email != "alice@example.com" {
		t.Fatalf("unexpected register response: %+v", resp)
	}

	// Duplicate email should return ErrConflict
	_, err = svc.Register(&RegisterRequest{
		Username: "alice2",
		Email:    "alice@example.com",
		Password: "password123",
	})
	if !errors.Is(err, httpapi.ErrConflict) {
		t.Fatalf("expected ErrConflict, got %v", err)
	}

	// Valid login
	loginResp, err := svc.Login(&LoginRequest{
		Email:    "ALICE@example.com",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("Login failed: %v", err)
	}
	if loginResp.Token == "" {
		t.Fatalf("expected token from login")
	}

	// Wrong password
	_, err = svc.Login(&LoginRequest{
		Email:    "alice@example.com",
		Password: "wrong",
	})
	if !errors.Is(err, httpapi.ErrUnauthorized) {
		t.Fatalf("expected ErrUnauthorized for wrong password, got %v", err)
	}
}

func TestTokenValidation(t *testing.T) {
	repo := newFakeRepo()
	hash, _ := bcrypt.GenerateFromPassword([]byte("secret123"), bcrypt.MinCost)
	id, _ := repo.Create(&User{Username: "bob", Email: "bob@example.com", PasswordHash: string(hash)})

	svc := NewService(repo, "test-secret")

	resp, err := svc.Login(&LoginRequest{Email: "bob@example.com", Password: "secret123"})
	if err != nil {
		t.Fatalf("Login failed: %v", err)
	}

	gotID, err := svc.GetUserIDFromToken(resp.Token)
	if err != nil || gotID != id {
		t.Fatalf("expected user ID %d, got %d (err=%v)", id, gotID, err)
	}

	// Expired token
	expired := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": id,
		"exp":     time.Now().Add(-time.Hour).Unix(),
	})
	expiredStr, _ := expired.SignedString([]byte("test-secret"))
	if _, err := svc.GetUserIDFromToken(expiredStr); !errors.Is(err, httpapi.ErrUnauthorized) {
		t.Fatalf("expected ErrUnauthorized for expired token, got %v", err)
	}
}
