package domain_test

import (
	"context"
	"testing"

	"github.com/noahjenkins/unifi-cli/internal/apperr"
	"github.com/noahjenkins/unifi-cli/internal/client"
	"github.com/noahjenkins/unifi-cli/internal/domain"
)

func TestPortGetNeedsADevice(t *testing.T) {
	devices := client.OfficialPath("sites", officialSiteID, "devices")
	device := map[string]any{"id": officialSwitchID, "name": "Switch", "interfaces": []any{"ports"}}
	api := &officialReadAPI{
		collections: map[string][]map[string]any{devices: {device}},
		details: map[string]map[string]any{devices + "/" + officialSwitchID: {
			"id": officialSwitchID, "name": "Switch",
			"interfaces": map[string]any{"ports": []any{map[string]any{"idx": 1}}},
		}},
	}
	svc := domain.NewPortService(api)
	if port, err := svc.Get(context.Background(), "Switch", 1); err != nil || port.PortIdx != 1 {
		t.Fatalf("Get(Switch, 1) = %+v, %v", port, err)
	}
	for _, query := range []string{"", " "} {
		if port, err := svc.Get(context.Background(), query, 1); !apperr.Is(err, apperr.ValidationFailed) {
			t.Errorf("Get(%q, 1) = %+v, %v, want validation_failed", query, port, err)
		}
	}
}

func TestPortClearAcceptsTheDefaultValue(t *testing.T) {
	// The sample port has the custom name AP-Uplink and profile prof-ap over the
	// defaults Port 12 and prof-all.
	for _, tt := range []struct {
		name                  string
		in                    domain.PortInput
		wantName, wantProfile string
	}{
		{"name", domain.PortInput{ClearName: true}, "Port 12", "prof-ap"},
		{"profile", domain.PortInput{ClearProfile: true}, "AP-Uplink", "prof-all"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			api := &fakePortAPI{devices: []map[string]any{sampleSwitchDevice()}}
			port, err := domain.NewPortService(api).ApplyUpdate(context.Background(), "Switch-Core", 12, tt.in)
			if err != nil || port.Name != tt.wantName || port.Profile != tt.wantProfile {
				t.Errorf("clear = %+v, %v, want name %q and profile %q", port, err, tt.wantName, tt.wantProfile)
			}

			ignored := &fakePortAPI{devices: []map[string]any{sampleSwitchDevice()}, ignorePuts: true}
			if _, err := domain.NewPortService(ignored).ApplyUpdate(context.Background(), "Switch-Core", 12, tt.in); !apperr.Is(err, apperr.Conflict) {
				t.Errorf("clear that was not stored: error = %v, want conflict", err)
			}
		})
	}
}
