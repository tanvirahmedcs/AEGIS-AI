package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type testStore struct {
	user    User
	session Session
	revoked bool
}

func (s *testStore) UserByEmail(context.Context, string) (User, error) { return s.user, nil }
func (s *testStore) CreateSession(_ context.Context, v Session) error  { s.session = v; return nil }
func (s *testStore) SessionUser(_ context.Context, h []byte, n time.Time) (User, Session, error) {
	if s.revoked || n.After(s.session.ExpiresAt) || string(h) != string(s.session.TokenHash) {
		return User{}, Session{}, ErrInvalidToken
	}
	return s.user, s.session, nil
}
func (s *testStore) RevokeSession(_ context.Context, h []byte, _ time.Time) error {
	if string(h) != string(s.session.TokenHash) {
		return ErrInvalidToken
	}
	s.revoked = true
	return nil
}
func TestPasswordHashAndVerify(t *testing.T) {
	h, e := HashPassword("correct horse battery staple")
	if e != nil {
		t.Fatal(e)
	}
	if !VerifyPassword(h, "correct horse battery staple") {
		t.Fatal("valid password rejected")
	}
	if VerifyPassword(h, "incorrect password") {
		t.Fatal("invalid password accepted")
	}
	if _, e := HashPassword("short"); e != ErrWeakPassword {
		t.Fatalf("weak password: %v", e)
	}
}
func TestLoginAuthenticateLogout(t *testing.T) {
	h, e := HashPassword("correct horse battery staple")
	if e != nil {
		t.Fatal(e)
	}
	st := &testStore{user: User{ID: "user-1", Email: "a@example.test", PasswordHash: h}}
	svc, e := NewService(st, time.Hour)
	if e != nil {
		t.Fatal(e)
	}
	token, _, e := svc.Login(context.Background(), " A@EXAMPLE.TEST ", "correct horse battery staple")
	if e != nil {
		t.Fatal(e)
	}
	u, e := svc.Authenticate(context.Background(), token)
	if e != nil || u.ID != "user-1" {
		t.Fatalf("auth user=%+v err=%v", u, e)
	}
	if e := svc.Logout(context.Background(), token); e != nil {
		t.Fatal(e)
	}
	if _, e := svc.Authenticate(context.Background(), token); e == nil {
		t.Fatal("revoked token accepted")
	}
}
func TestMiddlewareBearer(t *testing.T) {
	h, e := HashPassword("correct horse battery staple")
	if e != nil {
		t.Fatal(e)
	}
	st := &testStore{user: User{ID: "user-1", Email: "a@example.test", PasswordHash: h}}
	svc, _ := NewService(st, time.Hour)
	token, _, e := svc.Login(context.Background(), "a@example.test", "correct horse battery staple")
	if e != nil {
		t.Fatal(e)
	}
	handler := svc.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u, ok := UserFromContext(r.Context())
		if !ok || u.ID != "user-1" {
			t.Fatal("user missing")
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status=%d", rec.Code)
	}
}
