package domain_test

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	"github.com/noahjenkins/unifi-cli/internal/client"
	"github.com/noahjenkins/unifi-cli/internal/domain"
)

// switchingServiceWith serves the JSON array data as one switching collection.
// Decoding JSON gives the normalizers the same value types as the transport.
func switchingServiceWith(t *testing.T, collection, data string) *domain.SwitchingService {
	t.Helper()
	var items []map[string]any
	if err := json.Unmarshal([]byte(data), &items); err != nil {
		t.Fatal(err)
	}
	path := client.OfficialPath("sites", officialSiteID, "switching", collection)
	return domain.NewSwitchingService(&officialReadAPI{collections: map[string][]map[string]any{path: items}})
}

func TestListLAGsNormalizesFieldsAndSortsByTypeThenID(t *testing.T) {
	svc := switchingServiceWith(t, "lags", `[
		{"id": "lag-4", "type": "SWITCH_STACK", "switchStackId": "stack-1",
		 "members": [{"deviceId": "switch-3", "portIdxs": [5]}],
		 "metadata": {"origin": "USER_DEFINED"}},
		{"id": "lag-3", "type": "LOCAL",
		 "members": [{"deviceId": "switch-1", "portIdxs": [7, 8]}],
		 "metadata": {"origin": "USER_DEFINED"}},
		{"id": "lag-2", "type": "MULTI_CHASSIS", "mcLagDomainId": "domain-1",
		 "members": [{"deviceId": "switch-2", "portIdxs": [3, 4]}, {"deviceId": "switch-1", "portIdxs": [1]}],
		 "metadata": {"origin": "ORCHESTRATED"}},
		{"id": "lag-1", "type": "LOCAL",
		 "members": [{"deviceId": "switch-2", "portIdxs": [9, 10]}],
		 "metadata": {"origin": "USER_DEFINED"}}
	]`)

	got, err := svc.ListLAGs(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	// lag-3 comes before lag-2 because the type is compared before the ID.
	want := []domain.LAG{
		{ID: "lag-1", Type: "LOCAL", Members: []domain.SwitchingMember{{DeviceID: "switch-2", PortIdxs: []int{9, 10}}}, Origin: "USER_DEFINED"},
		{ID: "lag-3", Type: "LOCAL", Members: []domain.SwitchingMember{{DeviceID: "switch-1", PortIdxs: []int{7, 8}}}, Origin: "USER_DEFINED"},
		{ID: "lag-2", Type: "MULTI_CHASSIS", MCLAGDomainID: "domain-1", Members: []domain.SwitchingMember{{DeviceID: "switch-2", PortIdxs: []int{3, 4}}, {DeviceID: "switch-1", PortIdxs: []int{1}}}, Origin: "ORCHESTRATED"},
		{ID: "lag-4", Type: "SWITCH_STACK", SwitchStackID: "stack-1", Members: []domain.SwitchingMember{{DeviceID: "switch-3", PortIdxs: []int{5}}}, Origin: "USER_DEFINED"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("LAGs:\n got %#v\nwant %#v", got, want)
	}
}

func TestListMCLAGDomainsPreservesPeersAndLAGIDs(t *testing.T) {
	svc := switchingServiceWith(t, "mc-lag-domains", `[
		{"id": "domain-1", "name": "Core",
		 "peers": [
			{"deviceId": "switch-1", "linkPortIdxs": [49, 50], "role": "TOP"},
			{"deviceId": "switch-2", "linkPortIdxs": [51, 52], "role": "BOTTOM"}
		 ],
		 "lags": [{"id": "lag-2"}, {}, {"id": "lag-1"}],
		 "metadata": {"origin": "USER_DEFINED"}}
	]`)

	got, err := svc.ListMCLAGDomains(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	// The lags entry without an ID is omitted.
	want := []domain.MCLAGDomain{{
		ID: "domain-1", Name: "Core",
		Peers: []domain.MCLAGPeer{
			{DeviceID: "switch-1", LinkPortIdxs: []int{49, 50}, Role: "TOP"},
			{DeviceID: "switch-2", LinkPortIdxs: []int{51, 52}, Role: "BOTTOM"},
		},
		LAGIDs: []string{"lag-2", "lag-1"}, Origin: "USER_DEFINED",
	}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("MC-LAG domains:\n got %#v\nwant %#v", got, want)
	}
}

func TestListSwitchStacksPreservesDeviceAndLAGIDs(t *testing.T) {
	svc := switchingServiceWith(t, "switch-stacks", `[
		{"id": "stack-1", "name": "Stack A",
		 "members": [{"deviceId": "switch-2"}, {}, {"deviceId": "switch-1"}],
		 "lags": [{"id": ""}, {"id": "lag-4"}, {"id": "lag-3"}],
		 "metadata": {"origin": "USER_DEFINED"}}
	]`)

	got, err := svc.ListSwitchStacks(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	// The members and lags entries without an ID are omitted.
	want := []domain.SwitchStack{{
		ID: "stack-1", Name: "Stack A",
		DeviceIDs: []string{"switch-2", "switch-1"},
		LAGIDs:    []string{"lag-4", "lag-3"}, Origin: "USER_DEFINED",
	}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("switch stacks:\n got %#v\nwant %#v", got, want)
	}
}

// switchingLists names each switching collection with its list operation.
var switchingLists = []struct {
	collection string
	list       func(*domain.SwitchingService) (any, error)
}{
	{"lags", func(s *domain.SwitchingService) (any, error) { return s.ListLAGs(context.Background()) }},
	{"mc-lag-domains", func(s *domain.SwitchingService) (any, error) { return s.ListMCLAGDomains(context.Background()) }},
	{"switch-stacks", func(s *domain.SwitchingService) (any, error) { return s.ListSwitchStacks(context.Background()) }},
}

func TestSwitchingListsEncodeMissingNestedListsAsEmptyArrays(t *testing.T) {
	// The second MC-LAG record also covers a peer without link ports.
	const data = `[{"id": "a", "name": "A"}, {"id": "b", "name": "B", "peers": [{"deviceId": "switch-1", "role": "TOP"}]}]`
	want := map[string]string{
		"lags": `[{"id":"a","type":"","members":[],"origin":""},{"id":"b","type":"","members":[],"origin":""}]`,
		"mc-lag-domains": `[{"id":"a","name":"A","peers":[],"lag_ids":[],"origin":""},` +
			`{"id":"b","name":"B","peers":[{"device_id":"switch-1","link_port_idxs":[],"role":"TOP"}],"lag_ids":[],"origin":""}]`,
		"switch-stacks": `[{"id":"a","name":"A","device_ids":[],"lag_ids":[],"origin":""},{"id":"b","name":"B","device_ids":[],"lag_ids":[],"origin":""}]`,
	}
	for _, tt := range switchingLists {
		t.Run(tt.collection, func(t *testing.T) {
			items, err := tt.list(switchingServiceWith(t, tt.collection, data))
			if err != nil {
				t.Fatal(err)
			}
			got, err := json.Marshal(items)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != want[tt.collection] {
				t.Fatalf("JSON:\n got %s\nwant %s", got, want[tt.collection])
			}
		})
	}
}

func TestSwitchingListsReturnFetchErrors(t *testing.T) {
	for _, tt := range switchingLists {
		t.Run(tt.collection, func(t *testing.T) {
			wantErr := errors.New("fetch failed")
			path := client.OfficialPath("sites", officialSiteID, "switching", tt.collection)
			api := &officialReadAPI{errs: map[string]error{path: wantErr}}
			if items, err := tt.list(domain.NewSwitchingService(api)); !errors.Is(err, wantErr) {
				t.Fatalf("items=%#v err=%v, want %v", items, err, wantErr)
			}
		})
	}
}
