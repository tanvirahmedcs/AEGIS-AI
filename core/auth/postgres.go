package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

type PostgresStore struct{ db *sql.DB }

func NewPostgresStore(db *sql.DB) (*PostgresStore, error) {
	if db == nil {
		return nil, errors.New("database is required")
	}
	return &PostgresStore{db: db}, nil
}
func (p *PostgresStore) UserByEmail(ctx context.Context, email string) (User, error) {
	var u User
	err := p.db.QueryRowContext(ctx, "SELECT id::text,email,password_hash,disabled FROM aegis_users WHERE lower(email)=lower($1)", email).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Disabled)
	return u, err
}
func (p *PostgresStore) CreateSession(ctx context.Context, s Session) error {
	_, err := p.db.ExecContext(ctx, "INSERT INTO aegis_sessions(id,user_id,token_hash,expires_at) VALUES($1,$2::uuid,$3,$4)", s.ID, s.UserID, s.TokenHash, s.ExpiresAt)
	if err != nil {
		return fmt.Errorf("create session: %w", err)
	}
	return nil
}
func (p *PostgresStore) SessionUser(ctx context.Context, hash []byte, now time.Time) (User, Session, error) {
	var u User
	var s Session
	err := p.db.QueryRowContext(ctx, "SELECT u.id::text,u.email,u.password_hash,u.disabled,s.id,s.user_id::text,s.token_hash,s.expires_at,s.revoked_at FROM aegis_sessions s JOIN aegis_users u ON u.id=s.user_id WHERE s.token_hash=$1 AND s.revoked_at IS NULL AND s.expires_at>$2", hash, now).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Disabled, &s.ID, &s.UserID, &s.TokenHash, &s.ExpiresAt, &s.RevokedAt)
	return u, s, err
}
func (p *PostgresStore) RevokeSession(ctx context.Context, hash []byte, now time.Time) error {
	result, err := p.db.ExecContext(ctx, "UPDATE aegis_sessions SET revoked_at=$2 WHERE token_hash=$1 AND revoked_at IS NULL AND expires_at>$2", hash, now)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return ErrInvalidToken
	}
	return nil
}
