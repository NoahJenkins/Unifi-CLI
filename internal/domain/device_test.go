package domain_test

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/noahjenkins/unifi-cli/internal/client"
	"github.com/noahjenkins/unifi-cli/internal/domain"
)

func fixtureDevices(t *testing.T) []map[string]any {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("caller")
	}
	path := filepath.Join(filepath.Dir(file), "..", "client", "fixtures", "stat_device.json")
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var raw []map[string]any
	if err := client.DecodeData(b, &raw); err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestNormalizeDevice(t *testing.T) {
	raw := fixtureDevices(t)
	if len(raw) < 3 {
		t.Fatalf("fixture devices = %d, want >= 3", len(raw))
	}

	gw := domain.NormalizeDevice(raw[0])
	if gw.ID != "gw1" || gw.MAC != "aa:bb:cc:dd:ee:01" || gw.Name != "Gateway" {
		t.Fatalf("gateway identity: %+v", gw)
	}
	if gw.Model != "UDM-SE" || gw.Type != "ugw" {
		t.Fatalf("gateway model/type: %+v", gw)
	}
	if gw.State != "connected" {
		t.Fatalf("gateway state = %q, want connected", gw.State)
	}
	if gw.IP != "192.168.1.1" || gw.Version != "3.2.7" {
		t.Fatalf("gateway ip/version: %+v", gw)
	}
	if !gw.Adopted {
		t.Fatal("gateway should be adopted")
	}
	if gw.Uplink != "" {
		t.Fatalf("gateway uplink = %q, want empty", gw.Uplink)
	}

	ap := domain.NormalizeDevice(raw[1])
	if ap.Name != "AP-Office" {
		t.Fatalf("ap name = %q (display_name fallback)", ap.Name)
	}
	if ap.IP != "192.168.1.10" {
		t.Fatalf("ap ip from last_ip = %q", ap.IP)
	}
	if ap.Version != "6.6.55" {
		t.Fatalf("ap version from sw_version = %q", ap.Version)
	}
	if ap.Uplink != "aa:bb:cc:dd:ee:01" {
		t.Fatalf("ap uplink = %q", ap.Uplink)
	}
	if ap.Type != "uap" || ap.State != "connected" {
		t.Fatalf("ap type/state: %+v", ap)
	}

	sw := domain.NormalizeDevice(raw[2])
	if sw.Type != "usw" || sw.State != "disconnected" {
		t.Fatalf("switch type/state: %+v", sw)
	}
	if sw.Uplink != "aa:bb:cc:dd:ee:01" {
		t.Fatalf("switch uplink = %q", sw.Uplink)
	}
}

func TestNormalizeDeviceStateMapping(t *testing.T) {
	cases := map[int]string{
		0:  "disconnected",
		1:  "connected",
		2:  "pending",
		3:  "firmware_mismatch",
		4:  "upgrading",
		5:  "provisioning",
		6:  "heartbeat_missed",
		7:  "adopting",
		8:  "deleting",
		9:  "inform_error",
		10: "adopting_failed",
		11: "isolated",
	}
	for n, want := range cases {
		got := domain.NormalizeDevice(map[string]any{"state": float64(n)}).State
		if got != want {
			t.Fatalf("state %d = %q, want %q", n, got, want)
		}
	}
	got := domain.NormalizeDevice(map[string]any{"state": float64(99)}).State
	if got != "unknown" {
		t.Fatalf("unknown state = %q", got)
	}
}
