package domain_test

import (
	"context"
	"strings"
	"testing"

	"github.com/noahjenkins/unifi-cli/internal/apperr"
	"github.com/noahjenkins/unifi-cli/internal/domain"
)

func TestNetworkInputValidation(t *testing.T) {
	ctx := context.Background()
	svc := domain.NewNetworkService(networkMutationAPI())

	for _, tt := range []struct {
		in   domain.NetworkInput
		want string
	}{
		{in: domain.NetworkInput{Name: "", Purpose: "gateway"}, want: "network name"},
		{in: domain.NetworkInput{Name: "Bad VLAN", Purpose: "gateway", VLAN: intPtr(0)}, want: "VLAN"},
		{in: domain.NetworkInput{Name: "Bad VLAN", Purpose: "gateway", VLAN: intPtr(4095)}, want: "VLAN"},
		{in: domain.NetworkInput{Name: "Bad CIDR", Purpose: "gateway", VLAN: intPtr(30), Subnet: "192.0.2.1/33"}, want: "network subnet"},
		{in: domain.NetworkInput{Name: "Bad purpose", Purpose: "unsupported"}, want: "network purpose"},
		{in: domain.NetworkInput{Name: "Bad domain", Purpose: "gateway", VLAN: intPtr(30), DomainName: "bad_name"}, want: "DNS labels"},
	} {
		if _, err := svc.Create(ctx, tt.in); !apperr.Is(err, apperr.ValidationFailed) || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("Create(%+v) error = %v, want validation_failed about %q", tt.in, err, tt.want)
		}
	}

	if _, _, err := svc.Update(ctx, "LAN", domain.NetworkInput{}); !apperr.Is(err, apperr.ValidationFailed) {
		t.Fatalf("zero-field network update error = %v", err)
	}
}

func TestWlanInputValidation(t *testing.T) {
	ctx := context.Background()
	svc := domain.NewWlanService(wlanMutationAPI())

	for _, input := range []domain.WlanInput{
		{Name: "", Security: "open"},
		{Name: "Bad security", Security: "rot13"},
		{Name: "Bad band", Security: "open", Band: "900mhz"},
		{Name: "Missing PSK", Security: "wpapsk"},
		{Name: "Missing WPA2 PSK", Security: "wpa2_personal"},
		{Name: "Missing WPA3 PSK", Security: "wpa3_personal"},
		{Name: "Missing transition PSK", Security: "wpa2_wpa3_personal"},
	} {
		if _, err := svc.Create(ctx, input); !apperr.Is(err, apperr.ValidationFailed) {
			t.Errorf("Create(%+v) error = %v, want validation_failed", input, err)
		}
	}

	if _, _, err := svc.Update(ctx, "Main", domain.WlanInput{}); !apperr.Is(err, apperr.ValidationFailed) {
		t.Fatalf("zero-field WLAN update error = %v", err)
	}
}

func TestPortInputValidation(t *testing.T) {
	ctx := context.Background()
	svc := domain.NewPortService(&fakePortAPI{devices: devicesWithPorts()})

	if _, err := svc.Get(ctx, "Switch-Core", 0); !apperr.Is(err, apperr.ValidationFailed) {
		t.Fatalf("port index 0 error = %v", err)
	}
	if _, _, _, err := svc.PrepareUpdate(ctx, "Switch-Core", 12, domain.PortInput{}); !apperr.Is(err, apperr.ValidationFailed) {
		t.Fatalf("zero-field port update error = %v", err)
	}
	if _, _, _, err := svc.PrepareUpdate(ctx, "Switch-Core", 12, domain.PortInput{POE: "laser", SetPOE: true}); !apperr.Is(err, apperr.ValidationFailed) {
		t.Fatalf("unsupported PoE error = %v", err)
	}
}

func TestRequiredDeviceRenameAndResolverValidation(t *testing.T) {
	ctx := context.Background()
	deviceSvc := domain.NewDeviceService(&mutateDeviceAPI{devices: fixtureDevices(t)})
	if _, _, err := deviceSvc.Rename(ctx, "gw1", ""); !apperr.Is(err, apperr.ValidationFailed) {
		t.Fatalf("empty device name error = %v", err)
	}
	if _, err := deviceSvc.ApplyRename(ctx, "gw1", ""); !apperr.Is(err, apperr.ValidationFailed) {
		t.Fatalf("ApplyRename empty device name error = %v", err)
	}

	dnsAPI := &fakeDNSAPI{networks: fixtureNetworks(t)}
	dnsSvc := domain.NewDNSService(dnsAPI)
	for _, servers := range [][]string{nil, {"not-an-ip"}, {"192.0.2.53", ""}, {"192.0.2.1", "192.0.2.2", "192.0.2.3", "192.0.2.4", "192.0.2.5"}} {
		if _, _, err := dnsSvc.SetResolvers(ctx, "LAN", servers); !apperr.Is(err, apperr.ValidationFailed) {
			t.Errorf("SetResolvers(%q) error = %v, want validation_failed", servers, err)
		}
	}
}

func TestNullableUpdateFieldsUseExplicitClearSemantics(t *testing.T) {
	ctx := context.Background()

	networkSvc := domain.NewNetworkService(networkMutationAPI())
	networkPlan, _, err := networkSvc.Update(ctx, "LAN", domain.NetworkInput{ClearDomainName: true})
	if err != nil {
		t.Fatal(err)
	}
	networkAfter := networkPlan.Changes[0].After.(map[string]any)
	if value, ok := networkAfter["domain_name"]; !ok || value != "" {
		t.Fatalf("cleared network domain = %#v", networkAfter)
	}

	portSvc := domain.NewPortService(&fakePortAPI{devices: devicesWithPorts()})
	portPlan, _, _, err := portSvc.PrepareUpdate(ctx, "Switch-Core", 12, domain.PortInput{ClearName: true})
	if err != nil {
		t.Fatal(err)
	}
	portAfter := portPlan.Changes[0].After.(map[string]any)
	if value, ok := portAfter["name"]; !ok || value != "" {
		t.Fatalf("cleared port name = %#v", portAfter)
	}

}
