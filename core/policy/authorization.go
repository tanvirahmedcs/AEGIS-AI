package policy

import (
	"errors"
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"time"
)

var ErrInvalidAuthorization = errors.New("invalid authorization")

type Authorization struct {
	ID               string    `json:"id"`
	OrganizationID   string    `json:"organization_id"`
	ProjectID        string    `json:"project_id"`
	AssessmentID     string    `json:"assessment_id"`
	ApprovedBy       string    `json:"approved_by"`
	ApprovalEvidence string    `json:"approval_evidence"`
	ValidFrom        time.Time `json:"valid_from"`
	ExpiresAt        time.Time `json:"expires_at"`
	Scope            Scope     `json:"scope"`
}

type Scope struct {
	Targets         []string    `json:"targets"`
	ExcludedTargets []string    `json:"excluded_targets,omitempty"`
	Schemes         []string    `json:"schemes"`
	Ports           []PortRange `json:"ports"`
}

type PortRange struct {
	From uint16 `json:"from"`
	To   uint16 `json:"to"`
}

type Decision struct {
	Allowed bool   `json:"allowed"`
	Reason  string `json:"reason"`
}

func (a Authorization) Validate() error {
	for _, field := range []struct{ name, value string }{
		{"id", a.ID},
		{"organization_id", a.OrganizationID},
		{"project_id", a.ProjectID},
		{"assessment_id", a.AssessmentID},
		{"approved_by", a.ApprovedBy},
		{"approval_evidence", a.ApprovalEvidence},
	} {
		if strings.TrimSpace(field.value) == "" || strings.TrimSpace(field.value) != field.value {
			return fmt.Errorf("%w: %s is required and must not have surrounding whitespace", ErrInvalidAuthorization, field.name)
		}
	}
	if a.ValidFrom.IsZero() || a.ExpiresAt.IsZero() || !a.ValidFrom.Before(a.ExpiresAt) {
		return fmt.Errorf("%w: validity interval must have a start before its expiry", ErrInvalidAuthorization)
	}
	if len(a.Scope.Targets) == 0 || len(a.Scope.Schemes) == 0 || len(a.Scope.Ports) == 0 {
		return fmt.Errorf("%w: targets, schemes, and ports must be explicitly authorized", ErrInvalidAuthorization)
	}
	for _, target := range append(append([]string(nil), a.Scope.Targets...), a.Scope.ExcludedTargets...) {
		if _, err := parseScopeTarget(target); err != nil {
			return fmt.Errorf("%w: invalid scope target %q: %v", ErrInvalidAuthorization, target, err)
		}
	}
	for _, scheme := range a.Scope.Schemes {
		if scheme != "http" && scheme != "https" {
			return fmt.Errorf("%w: unsupported scheme %q", ErrInvalidAuthorization, scheme)
		}
	}
	for _, ports := range a.Scope.Ports {
		if ports.From == 0 || ports.To == 0 || ports.From > ports.To {
			return fmt.Errorf("%w: invalid port range %d-%d", ErrInvalidAuthorization, ports.From, ports.To)
		}
	}
	return nil
}

// Evaluate checks only the URL's scheme, host, and effective port. It does not
// resolve DNS names; execution workers must separately enforce resolved-IP scope.
func (a Authorization) Evaluate(target string, at time.Time) Decision {
	deny := func(reason string) Decision { return Decision{Allowed: false, Reason: reason} }
	if err := a.Validate(); err != nil {
		return deny("invalid_authorization")
	}
	if at.Before(a.ValidFrom) {
		return deny("authorization_not_yet_valid")
	}
	if !at.Before(a.ExpiresAt) {
		return deny("authorization_expired")
	}

	parsed, err := parseTargetURL(target)
	if err != nil {
		return deny("invalid_target")
	}
	scheme := strings.ToLower(parsed.Scheme)
	if !contains(a.Scope.Schemes, scheme) {
		return deny("scheme_not_authorized")
	}
	port := uint16(80)
	if scheme == "https" {
		port = 443
	}
	if parsed.Port() != "" {
		n, err := strconv.ParseUint(parsed.Port(), 10, 16)
		if err != nil || n == 0 {
			return deny("invalid_target")
		}
		port = uint16(n)
	}
	if !containsPort(a.Scope.Ports, port) {
		return deny("port_not_authorized")
	}

	host, err := normalizeHost(parsed.Hostname())
	if err != nil {
		return deny("invalid_target")
	}
	for _, excluded := range a.Scope.ExcludedTargets {
		if scopeTargetMatches(excluded, host) {
			return deny("target_excluded")
		}
	}
	for _, allowed := range a.Scope.Targets {
		if scopeTargetMatches(allowed, host) {
			return Decision{Allowed: true, Reason: "authorized"}
		}
	}
	return deny("target_out_of_scope")
}

type scopeTarget struct {
	host   string
	prefix netip.Prefix
	addr   netip.Addr
	isIP   bool
}

func parseScopeTarget(value string) (scopeTarget, error) {
	if strings.TrimSpace(value) != value || value == "" || strings.Contains(value, "*") {
		return scopeTarget{}, errors.New("target must be an exact hostname, IP address, or CIDR")
	}
	if prefix, err := netip.ParsePrefix(value); err == nil {
		return scopeTarget{prefix: prefix.Masked(), isIP: true}, nil
	}
	if addr, err := netip.ParseAddr(value); err == nil {
		if addr.Zone() != "" {
			return scopeTarget{}, errors.New("zoned IP addresses are not supported")
		}
		return scopeTarget{addr: addr.Unmap(), isIP: true}, nil
	}
	host, err := normalizeHost(value)
	if err != nil {
		return scopeTarget{}, err
	}
	return scopeTarget{host: host}, nil
}

func parseTargetURL(value string) (*url.URL, error) {
	parsed, err := url.Parse(value)
	if err != nil {
		return nil, err
	}
	if parsed.Opaque != "" || parsed.Host == "" || parsed.User != nil || parsed.Fragment != "" {
		return nil, errors.New("target must be an absolute URL without user info or fragment")
	}
	parsed.Scheme = strings.ToLower(parsed.Scheme)
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return nil, errors.New("only HTTP and HTTPS URLs are supported")
	}
	if _, err := normalizeHost(parsed.Hostname()); err != nil {
		return nil, err
	}
	if parsed.Port() != "" {
		if _, err := strconv.ParseUint(parsed.Port(), 10, 16); err != nil {
			return nil, err
		}
	}
	return parsed, nil
}

func normalizeHost(value string) (string, error) {
	value = strings.TrimSuffix(strings.ToLower(value), ".")
	if value == "" {
		return "", errors.New("host is empty")
	}
	if addr, err := netip.ParseAddr(value); err == nil {
		if addr.Zone() != "" {
			return "", errors.New("zoned IP addresses are not supported")
		}
		return addr.Unmap().String(), nil
	}
	if len(value) > 253 || net.ParseIP(value) != nil {
		return "", errors.New("invalid hostname")
	}
	for _, label := range strings.Split(value, ".") {
		if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return "", errors.New("invalid hostname")
		}
		for _, r := range label {
			if !(r >= 'a' && r <= 'z') && !(r >= '0' && r <= '9') && r != '-' {
				return "", errors.New("hostname must use ASCII letters, digits, and hyphens")
			}
		}
	}
	return value, nil
}

func scopeTargetMatches(rule, host string) bool {
	target, err := parseScopeTarget(rule)
	if err != nil {
		return false
	}
	if addr, err := netip.ParseAddr(host); err == nil {
		addr = addr.Unmap()
		if !target.isIP {
			return addr.String() == target.host
		}
		if target.prefix.IsValid() {
			if target.prefix.Addr().Is4In6() {
				addr = addr.Unmap()
			}
			return target.prefix.Contains(addr)
		}
		return target.addr == addr
	}
	if target.isIP {
		return false
	}
	return host == target.host || strings.HasSuffix(host, "."+target.host)
}

func contains(values []string, value string) bool {
	for _, candidate := range values {
		if candidate == value {
			return true
		}
	}
	return false
}

func containsPort(ranges []PortRange, port uint16) bool {
	for _, ports := range ranges {
		if port >= ports.From && port <= ports.To {
			return true
		}
	}
	return false
}
