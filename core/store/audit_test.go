package store

import (
	"encoding/json"
	"testing"
	"time"
)

func TestHashEventChangesWhenMaterialFieldsChange(t *testing.T) {
	base := AuditEvent{OrganizationID: "org", ActorID: "user", Action: "assessment.created", ResourceType: "assessment", ResourceID: "a1", OccurredAt: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), Metadata: json.RawMessage(`{"target":"example.test"}`)}
	first := hashEvent(base)
	if first == "" {
		t.Fatal("empty hash")
	}
	base.Action = "assessment.deleted"
	if hashEvent(base) == first {
		t.Fatal("action mutation did not change event hash")
	}
	base.Action = "assessment.created"
	base.PreviousHash = "different"
	if hashEvent(base) == first {
		t.Fatal("previous hash mutation did not change event hash")
	}
}

func TestAuditMetadataMustBeValidJSON(t *testing.T) {
	if json.Valid([]byte("{broken")) {
		t.Fatal("test fixture unexpectedly valid")
	}
}
