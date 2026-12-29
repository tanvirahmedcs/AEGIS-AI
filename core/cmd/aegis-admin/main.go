package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/tanvirahmedcs/AEGIS-AI/core/auth"
	"github.com/tanvirahmedcs/AEGIS-AI/core/store"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	expected := strings.TrimSpace(os.Getenv("AEGIS_BOOTSTRAP_TOKEN_SHA256"))
	provided := os.Getenv("AEGIS_BOOTSTRAP_TOKEN")
	if len(expected) != 64 || provided == "" {
		return errors.New("AEGIS_BOOTSTRAP_TOKEN_SHA256 and AEGIS_BOOTSTRAP_TOKEN are required")
	}
	decoded, err := hex.DecodeString(expected)
	if err != nil || len(decoded) != sha256.Size {
		return errors.New("bootstrap token digest must be a SHA-256 hex digest")
	}
	actual := sha256.Sum256([]byte(provided))
	if subtle.ConstantTimeCompare(decoded, actual[:]) != 1 {
		return errors.New("bootstrap token rejected")
	}

	email := strings.ToLower(strings.TrimSpace(os.Getenv("AEGIS_BOOTSTRAP_EMAIL")))
	password := os.Getenv("AEGIS_BOOTSTRAP_PASSWORD")
	orgName := strings.TrimSpace(os.Getenv("AEGIS_BOOTSTRAP_ORG_NAME"))
	orgSlug := strings.ToLower(strings.TrimSpace(os.Getenv("AEGIS_BOOTSTRAP_ORG_SLUG")))
	dsn := os.Getenv("AEGIS_DATABASE_URL")
	if email == "" || !strings.Contains(email, "@") || orgName == "" || orgSlug == "" || dsn == "" {
		return errors.New("bootstrap email, organization name/slug and database URL are required")
	}
	passwordHash, err := auth.HashPassword(password)
	if err != nil {
		return fmt.Errorf("password policy: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	db, err := store.OpenPostgres(ctx, dsn)
	if err != nil {
		return err
	}
	defer db.Close()
	if err := db.Migrate(ctx); err != nil {
		return err
	}
	userID, err := uuid()
	if err != nil {
		return err
	}
	orgID, err := uuid()
	if err != nil {
		return err
	}
	tx, err := db.DB().BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(728194630113)"); err != nil {
		return err
	}
	var consumed bool
	err = tx.QueryRowContext(ctx, "SELECT TRUE FROM aegis_bootstrap_state WHERE singleton=TRUE FOR UPDATE").Scan(&consumed)
	if err == nil {
		return errors.New("initial owner has already been provisioned")
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("check bootstrap state: %w", err)
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO aegis_users(id,email,password_hash) VALUES($1::uuid,$2,$3)", userID, email, passwordHash); err != nil {
		return fmt.Errorf("create owner user: %w", err)
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO aegis_organizations(id,name,slug) VALUES($1::uuid,$2,$3)", orgID, orgName, orgSlug); err != nil {
		return fmt.Errorf("create organization: %w", err)
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO aegis_memberships(organization_id,user_id,role,active) VALUES($1::uuid,$2::uuid,'owner',TRUE)", orgID, userID); err != nil {
		return fmt.Errorf("assign organization owner: %w", err)
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO aegis_bootstrap_state(singleton,consumed_by) VALUES(TRUE,$1::uuid)", userID); err != nil {
		return fmt.Errorf("consume bootstrap: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	log.Printf("initial owner provisioned: user=%s organization=%s", userID, orgID)
	return nil
}

func uuid() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}
