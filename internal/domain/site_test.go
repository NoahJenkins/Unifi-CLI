package domain_test

import (
	"testing"

	"github.com/noahjenkins/unifi-cli/internal/domain"
)

func fixtureSites(t *testing.T) []map[string]any {
	t.Helper()
	return legacyFixture(t, "self_sites.json")
}

func TestNormalizeSite(t *testing.T) {
	raw := fixtureSites(t)
	s0 := domain.NormalizeSite(raw[0])
	if s0.ID != "site1" || s0.Name != "default" || s0.Desc != "Default" {
		t.Fatalf("site0: %+v", s0)
	}
	if s0.Role != "admin" {
		t.Fatalf("role = %q", s0.Role)
	}
	s1 := domain.NormalizeSite(raw[1])
	if s1.Name != "office" || s1.Desc != "Office Site" {
		t.Fatalf("site1: %+v", s1)
	}
}
