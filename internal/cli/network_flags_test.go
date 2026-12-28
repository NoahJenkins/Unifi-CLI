package cli

import (
	"reflect"
	"testing"

	"github.com/noahjenkins/unifi-cli/internal/domain"
	"github.com/spf13/cobra"
)

func TestNetworkFlagsSetOnlyTheFieldsTheUserGave(t *testing.T) {
	vlan := 20
	tests := map[string]struct {
		value string
		want  domain.NetworkInput
	}{
		"name":                    {"Lab", domain.NetworkInput{Name: "Lab", SetName: true}},
		"vlan":                    {"20", domain.NetworkInput{VLAN: &vlan}},
		"subnet":                  {"192.0.2.1/24", domain.NetworkInput{Subnet: "192.0.2.1/24", SetSubnet: true}},
		"management":              {"switch", domain.NetworkInput{Purpose: "switch", SetPurpose: true}},
		"device":                  {"switch-1", domain.NetworkInput{DeviceID: "switch-1", SetDeviceID: true}},
		"enabled":                 {"false", domain.NetworkInput{SetEnabled: true}},
		"dhcp-mode":               {"relay", domain.NetworkInput{DHCPMode: "relay", SetDHCPMode: true}},
		"dhcp-range-start":        {"192.0.2.10", domain.NetworkInput{DHCPRangeStart: "192.0.2.10", SetDHCPRangeStart: true}},
		"dhcp-range-end":          {"192.0.2.20", domain.NetworkInput{DHCPRangeStop: "192.0.2.20", SetDHCPRangeStop: true}},
		"dhcp-lease-seconds":      {"60", domain.NetworkInput{DHCPLeaseTimeSeconds: 60, SetDHCPLeaseTimeSeconds: true}},
		"dhcp-conflict-detection": {"true", domain.NetworkInput{DHCPConflictDetectionEnabled: true, SetDHCPConflictDetectionEnabled: true}},
		"dhcp-relay-server":       {"192.0.2.2", domain.NetworkInput{DHCPRelayServerIPAddresses: []string{"192.0.2.2"}, SetDHCPRelayServerIPAddresses: true}},
		"dns-server":              {"192.0.2.3", domain.NetworkInput{DNSServerIPAddresses: []string{"192.0.2.3"}, SetDNSServerIPAddresses: true}},
		"domain-name":             {"lab.example", domain.NetworkInput{DomainName: "lab.example", SetDomainName: true}},
	}
	for name, tt := range tests {
		var flags networkFlags
		cmd := &cobra.Command{}
		flags.bind(cmd, "", "")
		if err := cmd.Flags().Set(name, tt.value); err != nil {
			t.Fatal(err)
		}
		tt.want.Enabled = name != "enabled" // the flag defaults to true
		if got := flags.input(cmd); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("--%s: input = %+v, want %+v", name, got, tt.want)
		}
	}
}
