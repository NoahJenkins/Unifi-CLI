package cli

import (
	"testing"

	"github.com/spf13/cobra"
)

func TestUpdateCommandsExposeSetAndClearFlags(t *testing.T) {
	if newNetworkUpdateCmd().Flags().Lookup("clear-domain-name") == nil {
		t.Error("network update is missing --clear-domain-name")
	}
	if newNetworkUpdateCmd().Flags().Lookup("mdns-forwarding") == nil {
		t.Error("network update is missing --mdns-forwarding")
	}
	for _, command := range []*cobra.Command{newNetworkCreateCmd(), newNetworkUpdateCmd()} {
		for _, flag := range []string{"device", "enabled", "dhcp-mode", "dhcp-range-start", "dhcp-range-end", "dhcp-lease-seconds", "dhcp-conflict-detection", "dhcp-relay-server", "dns-server", "domain-name"} {
			if command.Flags().Lookup(flag) == nil {
				t.Errorf("%s is missing --%s", command.CommandPath(), flag)
			}
		}
	}
	for _, command := range []*cobra.Command{newWlanCreateCmd(), newWlanUpdateCmd()} {
		for _, flag := range []string{"pmf-mode", "sae-anticlogging-seconds", "sae-sync-seconds", "fast-roaming", "wpa3-fast-roaming", "radius-profile", "radius-nas-id-source", "radius-nas-id", "coa", "wpa3-security-mode"} {
			if command.Flags().Lookup(flag) == nil {
				t.Errorf("%s is missing --%s", command.CommandPath(), flag)
			}
		}
	}
	for _, flag := range []string{"broadcasting-ap", "all-aps"} {
		if newWlanUpdateCmd().Flags().Lookup(flag) == nil {
			t.Errorf("wlan update is missing --%s", flag)
		}
	}
	if newPortUpdateCmd().Flags().Lookup("clear-name") == nil {
		t.Error("port update is missing --clear-name")
	}
	for _, flag := range []string{"description", "clear-description", "source-zone", "destination-zone", "ip-version", "protocol", "logging-enabled"} {
		if newFirewallUpdateCmd().Flags().Lookup(flag) == nil {
			t.Errorf("firewall update is missing --%s", flag)
		}
	}
}
