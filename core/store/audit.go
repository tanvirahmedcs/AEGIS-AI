package store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

var (
	ErrInvalidAuditEvent = errors.New("invalid audit event")
	ErrAuditIntegrity    = errors.New("audit chain integrity failure")
)

type AuditEvent struct {
	ID             int64           `json:"id"`
	OrganizationID string          `json:"organization_id"`
	ActorID        string          `json:"actor_id"`
	Action         string          `json:"action"`
	ResourceType   string          `json:"resource_type"`
	ResourceID     string          `json:"resource_id"`
	OccurredAt     time.Time       `json:"occurred_at"`
	Metadata       json.RawMessage `json:"metadata"`
	PreviousHash   string          `json:"previous_hash"`
	Hash           string          `json:"hash"`
}

type AuditStore interface {
	Append(context.Context, AuditEvent) (AuditEvent, error)
	VerifyOrganization(context.Context, string) error
}

type Postgres struct { db *sql.DB }

func OpenPostgres(ctx context.Context, dsn string) (*Postgres, error) {
	if strings.TrimSpace(dsn) == "" { return nil, errors.New("database DSN is required") }
	db, err := sql.Open("pgx", dsn)
	if err != nil { return nil, fmt.Errorf("open postgres: %w", err) }
	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30*time.Minute)
	p := &Postgres{db: db}
	if err := db.PingContext(ctx); err != nil { _ = db.Close(); return nil, fmt.Errorf("ping postgres: %w", err) }
	return p, nil
}

func (p *Postgres) Close() error { return p.db.Close() }

func (p *Postgres) Migrate(ctx context.Context) error {
	_, err := p.db.ExecContext(ctx, schema)
	if err != nil { return fmt.Errorf("apply audit schema: %w", err) }
	return nil
}

func (p *Postgres) Append(ctx context.Context, event AuditEvent) (AuditEvent, error) {
	if p == nil || p.db == nil || strings.TrimSpace(event.OrganizationID)=="" ||
		strings.TrimSpace(event.ActorID)=="" || strings.TrimSpace(event.Action)=="" ||
		strings.TrimSpace(event.ResourceType)=="" || strings.TrimSpace(event.ResourceID)=="" {
		return AuditEvent{}, ErrInvalidAuditEvent
	}
	if len(event.Metadata)==0 { event.Metadata=json.RawMessage(`{}`) }
	canonical, canonicalErr := canonicalJSON(event.Metadata)
	if canonicalErr != nil { return AuditEvent{}, ErrInvalidAuditEvent }
	event.Metadata = canonical
	tx, err := p.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil { return AuditEvent{}, err }
	defer func(){ _ = tx.Rollback() }()
	// Serialize appends per organization so concurrent writers cannot fork a chain.
	if _, err = tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1, 0))", event.OrganizationID); err != nil { return AuditEvent{}, err }
	var previous string
	err = tx.QueryRowContext(ctx, "SELECT event_hash FROM aegis_audit_events WHERE organization_id=$1 ORDER BY id DESC LIMIT 1", event.OrganizationID).Scan(&previous)
	if err != nil && !errors.Is(err, sql.ErrNoRows) { return AuditEvent{}, err }
	event.OccurredAt = time.Now().UTC().Truncate(time.Microsecond)
	event.PreviousHash = previous
	event.Hash = hashEvent(event)
	err = tx.QueryRowContext(ctx, `INSERT INTO aegis_audit_events
(organization_id, actor_id, action, resource_type, resource_id, occurred_at, metadata, previous_hash, event_hash)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING id`,
		event.OrganizationID,event.ActorID,event.Action,event.ResourceType,event.ResourceID,event.OccurredAt,[]byte(event.Metadata),event.PreviousHash,event.Hash).Scan(&event.ID)
	if err != nil { return AuditEvent{}, err }
	if err=tx.Commit(); err != nil { return AuditEvent{}, err }
	return event,nil
}

func (p *Postgres) VerifyOrganization(ctx context.Context, organizationID string) error {
	rows, err := p.db.QueryContext(ctx, `SELECT actor_id, action, resource_type, resource_id, occurred_at, metadata, previous_hash, event_hash
FROM aegis_audit_events WHERE organization_id=$1 ORDER BY id ASC`, organizationID)
	if err != nil { return err }
	defer rows.Close()
	previous := ""
	for rows.Next() {
		var e AuditEvent
		var metadata []byte
		if err:=rows.Scan(&e.ActorID,&e.Action,&e.ResourceType,&e.ResourceID,&e.OccurredAt,&metadata,&e.PreviousHash,&e.Hash); err!=nil { return err }
		e.OrganizationID=organizationID
		e.Metadata=metadata
		if e.PreviousHash!=previous || hashEvent(e)!=e.Hash { return ErrAuditIntegrity }
		previous=e.Hash
	}
	return rows.Err()
}

func canonicalJSON(raw []byte) (json.RawMessage, error) {
	var value any
	if err := json.Unmarshal(raw, &value); err != nil { return nil, err }
	encoded, err := json.Marshal(value)
	return json.RawMessage(encoded), err
}

func hashEvent(e AuditEvent) string {
	canonical := struct {
		OrganizationID string `json:"organization_id"`
		ActorID string `json:"actor_id"`
		Action string `json:"action"`
		ResourceType string `json:"resource_type"`
		ResourceID string `json:"resource_id"`
		OccurredAt time.Time `json:"occurred_at"`
		Metadata json.RawMessage `json:"metadata"`
		PreviousHash string `json:"previous_hash"`
	}{e.OrganizationID,e.ActorID,e.Action,e.ResourceType,e.ResourceID,e.OccurredAt,e.Metadata,e.PreviousHash}
	b,_:=json.Marshal(canonical)
	sum:=sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

const schema = `
CREATE TABLE IF NOT EXISTS aegis_audit_events (
 id BIGSERIAL PRIMARY KEY,
 organization_id TEXT NOT NULL,
 actor_id TEXT NOT NULL,
 action TEXT NOT NULL,
 resource_type TEXT NOT NULL,
 resource_id TEXT NOT NULL,
 occurred_at TIMESTAMPTZ NOT NULL,
 metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
 previous_hash TEXT NOT NULL DEFAULT '',
 event_hash TEXT NOT NULL,
 UNIQUE (organization_id, id)
);
CREATE INDEX IF NOT EXISTS aegis_audit_org_time_idx ON aegis_audit_events (organization_id, occurred_at DESC);
CREATE OR REPLACE FUNCTION aegis_reject_audit_mutation() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN RAISE EXCEPTION 'aegis audit events are append-only'; END;
$$;
DROP TRIGGER IF EXISTS aegis_audit_no_update ON aegis_audit_events;
CREATE TRIGGER aegis_audit_no_update BEFORE UPDATE OR DELETE ON aegis_audit_events
FOR EACH ROW EXECUTE FUNCTION aegis_reject_audit_mutation();
`
