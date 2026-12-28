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

func TestPortClearNameAcceptsTheDefaultName(t *testing.T) {
	// The sample port has the custom name AP-Uplink and the default name Port 12.
	api := &fakePortAPI{devices: []map[string]any{sampleSwitchDevice()}}
	port, err := domain.NewPortService(api).ApplyUpdate(context.Background(), "Switch-Core", 12, domain.PortInput{ClearName: true})
	if err != nil || port.Name != "Port 12" {
		t.Errorf("clear name = %+v, %v, want the default name", port, err)
	}

	ignored := &fakePortAPI{devices: []map[string]any{sampleSwitchDevice()}, ignorePuts: true}
	if _, err := domain.NewPortService(ignored).ApplyUpdate(context.Background(), "Switch-Core", 12, domain.PortInput{ClearName: true}); !apperr.Is(err, apperr.Conflict) {
		t.Errorf("clear name that was not stored: error = %v, want conflict", err)
	}
}
