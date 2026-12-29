package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunValidatesAuthorizationAndDeniesOutOfScopeTarget(t *testing.T) {
	path := filepath.Join(t.TempDir(), "authorization.json")
	const document = `{
		"id":"auth-1",
		"organization_id":"org-1",
		"project_id":"project-1",
		"assessment_id":"assessment-1",
		"approved_by":"user-1",
		"approval_evidence":"evidence://approval/1",
		"valid_from":"2026-01-01T00:00:00Z",
		"expires_at":"2027-01-01T00:00:00Z",
		"scope":{"targets":["example.test"],"schemes":["https"],"ports":[{"from":443,"to":443}]}
	}`
	if err := os.WriteFile(path, []byte(document), 0600); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	err := run([]string{"check", "--authorization", path, "--target", "https://outside.test", "--at", "2026-06-01T00:00:00Z"}, &stdout, &stderr)
	if err == nil || !strings.Contains(err.Error(), "target_out_of_scope") {
		t.Fatalf("run() error = %v, want out-of-scope denial", err)
	}
	if !strings.Contains(stdout.String(), `"allowed":false`) {
		t.Fatalf("stdout = %q, want structured denial", stdout.String())
	}
}

func TestReadAuthorizationRejectsUnknownFields(t *testing.T) {
	path := filepath.Join(t.TempDir(), "authorization.json")
	if err := os.WriteFile(path, []byte(`{"unexpected":true}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := readAuthorization(path); err == nil {
		t.Fatal("readAuthorization() accepted an unknown field")
	}
}

func TestReadAuthorizationRejectsDuplicateFields(t *testing.T) {
	path := filepath.Join(t.TempDir(), "authorization.json")
	if err := os.WriteFile(path, []byte(`{"id":"first","id":"second"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := readAuthorization(path); err == nil || !strings.Contains(err.Error(), "duplicate JSON field") {
		t.Fatalf("readAuthorization() error = %v, want duplicate-field rejection", err)
	}
}
