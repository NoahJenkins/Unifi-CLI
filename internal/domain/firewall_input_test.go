package domain_test

import (
	"context"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/noahjenkins/unifi-cli/internal/apperr"
	"github.com/noahjenkins/unifi-cli/internal/domain"
)

func TestFirewallRejectsExplicitEmptyEnumValues(t *testing.T) {
	create := domain.FirewallInput{Name: "x", Action: "block", SourceZone: "Internal", DestinationZone: "External"}
	tests := []struct {
		name, want string
		update     domain.FirewallInput
		create     func(domain.FirewallInput) domain.FirewallInput
	}{
		{name: "protocol", want: "firewall protocol", update: domain.FirewallInput{SetProtocol: true},
			create: func(in domain.FirewallInput) domain.FirewallInput { in.SetProtocol = true; return in }},
		{name: "IP version", want: "firewall IP version", update: domain.FirewallInput{SetIPVersion: true},
			create: func(in domain.FirewallInput) domain.FirewallInput { in.SetIPVersion = true; return in }},
		{name: "action", want: "firewall action", update: domain.FirewallInput{SetAction: true},
			create: func(in domain.FirewallInput) domain.FirewallInput { in.Action, in.SetAction = "", true; return in }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := newModernFirewallAPI(t)
			svc := domain.NewFirewallService(api)
			if _, _, err := svc.Update(context.Background(), allowDNSPolicyID, tt.update); !apperr.Is(err, apperr.ValidationFailed) || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("update error = %v, want %q validation failure", err, tt.want)
			}
			if _, err := svc.Create(context.Background(), tt.create(create)); !apperr.Is(err, apperr.ValidationFailed) {
				t.Errorf("create error = %v, want validation failure", err)
			}
			if len(firewallMutationCalls(api.calls)) != 0 {
				t.Fatalf("invalid input wrote: %+v", api.calls)
			}
		})
	}
}

// Enum flags are accepted in any letter case, so the case must not change the
// request that is sent.
func TestFirewallEnumLetterCaseDoesNotChangeRequest(t *testing.T) {
	updateBody := func(t *testing.T, in domain.FirewallInput) (any, error) {
		t.Helper()
		api := newModernFirewallAPI(t)
		_, err := domain.NewFirewallService(api).ApplyUpdate(context.Background(), allowDNSPolicyID, in)
		if puts := firewallCalls(api.calls, http.MethodPut); len(puts) == 1 {
			return puts[0].body, nil
		}
		return nil, err
	}
	createBody := func(t *testing.T, in domain.FirewallInput) (any, error) {
		t.Helper()
		api := newModernFirewallAPI(t)
		in.Name, in.SourceZone, in.DestinationZone = "x", "Internal", "External"
		_, err := domain.NewFirewallService(api).ApplyCreate(context.Background(), in)
		if posts := firewallCalls(api.calls, http.MethodPost); len(posts) == 1 {
			return posts[0].body, nil
		}
		return nil, err
	}
	tests := []struct {
		name string
		send func(*testing.T, domain.FirewallInput) (any, error)
		in   domain.FirewallInput
	}{
		{"update unchanged action", updateBody, domain.FirewallInput{Action: "allow", SetAction: true}},
		{"update action with rename", updateBody, domain.FirewallInput{Action: "allow", SetAction: true, Name: "Renamed", SetName: true}},
		{"update return traffic", updateBody, domain.FirewallInput{Action: "allow", SetAction: true, SetAllowReturnTraffic: true}},
		{"update protocol all", updateBody, domain.FirewallInput{Protocol: "all", SetProtocol: true}},
		{"update protocol preset", updateBody, domain.FirewallInput{Protocol: "tcp_udp", SetProtocol: true}},
		{"update incompatible scope", updateBody, domain.FirewallInput{IPVersion: "ipv4", SetIPVersion: true, Protocol: "icmpv6", SetProtocol: true}},
		{"update incompatible IP version", updateBody, domain.FirewallInput{IPVersion: "ipv6", SetIPVersion: true, Protocol: "icmp", SetProtocol: true}},
		{"create allow", createBody, domain.FirewallInput{Action: "allow", AllowReturnTraffic: true, SetAllowReturnTraffic: true}},
		{"create preset", createBody, domain.FirewallInput{Action: "block", IPVersion: "ipv4", Protocol: "tcp_udp"}},
		{"create incompatible scope", createBody, domain.FirewallInput{Action: "block", IPVersion: "ipv4_and_ipv6", Protocol: "icmp"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			upper := tt.in
			upper.Action = strings.ToUpper(upper.Action)
			upper.IPVersion = strings.ToUpper(upper.IPVersion)
			upper.Protocol = strings.ToUpper(upper.Protocol)
			want, wantErr := tt.send(t, tt.in)
			got, gotErr := tt.send(t, upper)
			if !reflect.DeepEqual(got, want) || !reflect.DeepEqual(gotErr, wantErr) {
				t.Fatalf("uppercase = (%#v, %v)\nlowercase = (%#v, %v)", got, gotErr, want, wantErr)
			}
		})
	}
}
