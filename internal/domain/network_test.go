package domain_test

import (
	"testing"

	"github.com/noahjenkins/unifi-cli/internal/domain"
)

func fixtureNetworks(t *testing.T) []map[string]any {
	t.Helper()
	return legacyFixture(t, "rest_networkconf.json")
}

func TestNormalizeNetwork(t *testing.T) {
	raw := fixtureNetworks(t)
	if len(raw) < 4 {
		t.Fatalf("fixture networks = %d, want >= 4", len(raw))
	}

	lan := domain.NormalizeNetwork(raw[0])
	if lan.ID != "net1" || lan.Name != "LAN" || lan.Purpose != "corporate" {
		t.Fatalf("lan identity: %+v", lan)
	}
	if lan.VLAN != nil {
		t.Fatalf("lan vlan = %v, want nil", *lan.VLAN)
	}
	if lan.Subnet != "192.168.1.1/24" || !lan.DHCPEnabled || lan.DomainName != "local" {
		t.Fatalf("lan fields: %+v", lan)
	}
	if lan.WAN {
		t.Fatal("lan should not be WAN")
	}

	iot := domain.NormalizeNetwork(raw[1])
	if iot.VLAN == nil || *iot.VLAN != 20 {
		t.Fatalf("iot vlan: %+v", iot.VLAN)
	}
	if iot.Subnet != "192.168.20.1/24" || iot.DomainName != "iot.local" {
		t.Fatalf("iot: %+v", iot)
	}

	guest := domain.NormalizeNetwork(raw[2])
	if guest.Purpose != "guest" || guest.Subnet != "192.168.30.1/24" {
		t.Fatalf("guest: %+v", guest)
	}
	if guest.VLAN == nil || *guest.VLAN != 30 {
		t.Fatalf("guest vlan: %+v", guest.VLAN)
	}
	if guest.DHCPEnabled {
		t.Fatal("guest dhcp should be false")
	}

	wan := domain.NormalizeNetwork(raw[3])
	if !wan.WAN || wan.Purpose != "wan" || wan.Name != "WAN" {
		t.Fatalf("wan: %+v", wan)
	}
}

func intPtr(v int) *int { return &v }
