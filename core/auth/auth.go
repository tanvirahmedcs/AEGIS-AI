package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"golang.org/x/crypto/argon2"
	"net/http"
	"strings"
	"time"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInvalidToken       = errors.New("invalid or expired session")
	ErrWeakPassword       = errors.New("password must contain between 12 and 1024 bytes")
	ErrUnavailable        = errors.New("authentication store unavailable")
)

type User struct {
	ID           string
	Email        string
	PasswordHash string
	Disabled     bool
}
type Session struct {
	ID        string
	UserID    string
	TokenHash []byte
	ExpiresAt time.Time
	RevokedAt *time.Time
}
type Store interface {
	UserByEmail(context.Context, string) (User, error)
	CreateSession(context.Context, Session) error
	SessionUser(context.Context, []byte, time.Time) (User, Session, error)
	RevokeSession(context.Context, []byte, time.Time) error
}
type Service struct {
	store Store
	ttl   time.Duration
	now   func() time.Time
}

func NewService(store Store, ttl time.Duration) (*Service, error) {
	if store == nil || ttl < time.Minute || ttl > 30*24*time.Hour {
		return nil, errors.New("auth store and session TTL between one minute and 30 days are required")
	}
	return &Service{store: store, ttl: ttl, now: time.Now}, nil
}
func HashPassword(password string) (string, error) {
	if len(password) < 12 || len(password) > 1024 {
		return "", ErrWeakPassword
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key := argon2.IDKey([]byte(password), salt, 3, 64*1024, 2, 32)
	return "$argon2id$v=19$m=65536,t=3,p=2$" + base64.RawStdEncoding.EncodeToString(salt) + "$" + base64.RawStdEncoding.EncodeToString(key), nil
}
func VerifyPassword(encoded, password string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != "argon2id" || parts[2] != "v=19" || parts[3] != "m=65536,t=3,p=2" {
		return false
	}
	salt, e1 := base64.RawStdEncoding.DecodeString(parts[4])
	expected, e2 := base64.RawStdEncoding.DecodeString(parts[5])
	if e1 != nil || e2 != nil || len(salt) != 16 || len(expected) != 32 {
		return false
	}
	actual := argon2.IDKey([]byte(password), salt, 3, 64*1024, 2, 32)
	return subtle.ConstantTimeCompare(actual, expected) == 1
}
func (s *Service) Login(ctx context.Context, email, password string) (string, time.Time, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || password == "" || len(password) > 1024 {
		return "", time.Time{}, ErrInvalidCredentials
	}
	user, err := s.store.UserByEmail(ctx, email)
	if err != nil || user.Disabled || !VerifyPassword(user.PasswordHash, password) {
		return "", time.Time{}, ErrInvalidCredentials
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", time.Time{}, ErrUnavailable
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	expires := s.now().UTC().Add(s.ttl)
	hash := sha256.Sum256([]byte(token))
	session := Session{ID: base64.RawURLEncoding.EncodeToString(raw[:16]), UserID: user.ID, TokenHash: hash[:], ExpiresAt: expires}
	if err := s.store.CreateSession(ctx, session); err != nil {
		return "", time.Time{}, ErrUnavailable
	}
	return token, expires, nil
}
func (s *Service) Authenticate(ctx context.Context, token string) (User, error) {
	if len(token) < 40 || len(token) > 128 {
		return User{}, ErrInvalidToken
	}
	hash := sha256.Sum256([]byte(token))
	user, _, err := s.store.SessionUser(ctx, hash[:], s.now().UTC())
	if err != nil || user.Disabled {
		return User{}, ErrInvalidToken
	}
	return user, nil
}
func (s *Service) Logout(ctx context.Context, token string) error {
	if len(token) < 40 || len(token) > 128 {
		return ErrInvalidToken
	}
	hash := sha256.Sum256([]byte(token))
	if err := s.store.RevokeSession(ctx, hash[:], s.now().UTC()); err != nil {
		return ErrInvalidToken
	}
	return nil
}

type userContextKey struct{}

func UserFromContext(ctx context.Context) (User, bool) {
	u, ok := ctx.Value(userContextKey{}).(User)
	return u, ok
}
func (s *Service) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		user, err := s.Authenticate(r.Context(), strings.TrimSpace(strings.TrimPrefix(header, "Bearer ")))
		if err != nil {
			w.Header().Set("WWW-Authenticate", "Bearer")
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userContextKey{}, user)))
	})
}
