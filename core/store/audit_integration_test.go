package store

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestPostgresAuditAppendVerifyAndImmutability(t *testing.T) {
	dsn := os.Getenv("AEGIS_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("AEGIS_TEST_DATABASE_URL is not configured")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	db, err := OpenPostgres(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	org := "integration-" + time.Now().UTC().Format("20060102150405.000000000")
	first, err := db.Append(ctx, AuditEvent{OrganizationID: org, ActorID: "test-user", Action: "test.created", ResourceType: "test", ResourceID: "one"})
	if err != nil {
		t.Fatal(err)
	}
	second, err := db.Append(ctx, AuditEvent{OrganizationID: org, ActorID: "test-user", Action: "test.updated", ResourceType: "test", ResourceID: "one"})
	if err != nil {
		t.Fatal(err)
	}
	if second.PreviousHash != first.Hash {
		t.Fatal("second event does not chain to first")
	}
	if err := db.VerifyOrganization(ctx, org); err != nil {
		t.Fatalf("verify chain: %v", err)
	}
	if _, err := db.db.ExecContext(ctx, "UPDATE aegis_audit_events SET action='tampered' WHERE organization_id=$1", org); err == nil {
		t.Fatal("audit update unexpectedly succeeded")
	}
	if _, err := db.db.ExecContext(ctx, "DELETE FROM aegis_audit_events WHERE organization_id=$1", org); err == nil {
		t.Fatal("audit delete unexpectedly succeeded")
	}
}
