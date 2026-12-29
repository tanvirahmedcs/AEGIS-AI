package policy

import (
	"errors"
	"testing"
	"time"
)

func testAuthorization() Authorization {
	return Authorization{
		ID:               "auth-1",
		OrganizationID:   "org-1",
		ProjectID:        "project-1",
		AssessmentID:     "assessment-1",
		ApprovedBy:       "user-1",
		ApprovalEvidence: "evidence://approval/1",
		ValidFrom:        time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		ExpiresAt:        time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC),
		Scope: Scope{
			Targets:         []string{"example.test", "192.0.2.0/24"},
			ExcludedTargets: []string{"admin.example.test"},
			Schemes:         []string{"http", "https"},
			Ports:           []PortRange{{From: 80, To: 80}, {From: 443, To: 443}},
		},
	}
}

func TestEvaluateAllowsAuthorizedDomainAndSubdomains(t *testing.T) {
	auth := testAuthorization()
	for _, target := range []string{
		"https://example.test",
		"https://app.example.test:443/login",
		"http://192.0.2.12",
	} {
		if decision := auth.Evaluate(target, time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)); !decision.Allowed {
			t.Errorf("Evaluate(%q) = %+v, want allowed", target, decision)
		}
	}
}

func TestEvaluateFailsClosedForScopeAndAuthorizationViolations(t *testing.T) {
	auth := testAuthorization()
	at := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	tests := []struct {
		name, target, reason string
		at                   time.Time
	}{
		{"excluded host", "https://admin.example.test", "target_excluded", at},
		{"similar suffix", "https://notexample.test", "target_out_of_scope", at},
		{"unauthorized port", "https://example.test:8443", "port_not_authorized", at},
		{"unauthorized scheme", "ftp://example.test", "invalid_target", at},
		{"userinfo", "https://example.test@attacker.test", "invalid_target", at},
		{"not yet valid", "https://example.test", "authorization_not_yet_valid", time.Date(2025, 12, 31, 23, 59, 59, 0, time.UTC)},
		{"expired", "https://example.test", "authorization_expired", auth.ExpiresAt},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			decision := auth.Evaluate(test.target, test.at)
			if decision.Allowed || decision.Reason != test.reason {
				t.Fatalf("Evaluate() = %+v, want denied with reason %q", decision, test.reason)
			}
		})
	}
}

func TestValidateRequiresExplicitScope(t *testing.T) {
	auth := testAuthorization()
	auth.Scope.Ports = nil
	if err := auth.Validate(); !errors.Is(err, ErrInvalidAuthorization) {
		t.Fatalf("Validate() error = %v, want ErrInvalidAuthorization", err)
	}
}

func TestValidateRejectsWildcardAndMalformedScope(t *testing.T) {
	for _, target := range []string{"*.example.test", "example..test", "https://example.test"} {
		t.Run(target, func(t *testing.T) {
			auth := testAuthorization()
			auth.Scope.Targets = []string{target}
			if err := auth.Validate(); !errors.Is(err, ErrInvalidAuthorization) {
				t.Fatalf("Validate() error = %v, want ErrInvalidAuthorization", err)
			}
		})
	}
}

func TestEvaluateMatchesIPv6CIDR(t *testing.T) {
	auth := testAuthorization()
	auth.Scope.Targets = []string{"2001:db8::/32"}
	decision := auth.Evaluate("https://[2001:db8::5]", time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC))
	if !decision.Allowed {
		t.Fatalf("Evaluate() = %+v, want allowed", decision)
	}
}

func TestAuthorizationRejectsExpiredAndOutOfScope(t *testing.T) {
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	a := Authorization{ID: "a", OrganizationID: "o", ProjectID: "p", AssessmentID: "s", ApprovedBy: "u", ApprovalEvidence: "signed engagement letter", ValidFrom: now.Add(-time.Hour), ExpiresAt: now.Add(time.Hour), Scope: Scope{Targets: []string{"example.com"}, Schemes: []string{"https"}, Ports: []PortRange{{From: 443, To: 443}}}}
	if d := a.Evaluate("https://app.example.com", now); !d.Allowed {
		t.Fatalf("expected allowed: %+v", d)
	}
	if d := a.Evaluate("https://evil.test", now); d.Allowed {
		t.Fatal("out of scope target allowed")
	}
	if d := a.Evaluate("http://example.com", now); d.Allowed {
		t.Fatal("unauthorized scheme allowed")
	}
	if d := a.Evaluate("https://example.com", now.Add(2*time.Hour)); d.Allowed {
		t.Fatal("expired authorization allowed")
	}
}
func TestAuthorizationExcludedTargetOverridesParent(t *testing.T) {
	now := time.Now().UTC()
	a := Authorization{ID: "a", OrganizationID: "o", ProjectID: "p", AssessmentID: "s", ApprovedBy: "u", ApprovalEvidence: "signed scope", ValidFrom: now.Add(-time.Minute), ExpiresAt: now.Add(time.Hour), Scope: Scope{Targets: []string{"example.com"}, ExcludedTargets: []string{"admin.example.com"}, Schemes: []string{"https"}, Ports: []PortRange{{From: 443, To: 443}}}}
	if d := a.Evaluate("https://admin.example.com", now); d.Allowed || d.Reason != "target_excluded" {
		t.Fatalf("excluded host decision: %+v", d)
	}
}
