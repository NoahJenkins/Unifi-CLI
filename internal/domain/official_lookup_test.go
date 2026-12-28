package domain_test

import (
	"context"
	"testing"

	"github.com/noahjenkins/unifi-cli/internal/apperr"
	"github.com/noahjenkins/unifi-cli/internal/client"
	"github.com/noahjenkins/unifi-cli/internal/domain"
)

func TestOfficialListsSortByNameThenID(t *testing.T) {
	path := client.OfficialPath("sites", officialSiteID, "radius", "profiles")
	api := &officialReadAPI{collections: map[string][]map[string]any{path: {
		{"id": "3", "name": "B"}, {"id": "2", "name": "A"}, {"id": "1", "name": "A"},
	}}}
	profiles, err := domain.NewRadiusService(api).ListProfiles(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	got := ""
	for _, profile := range profiles {
		got += profile.ID
	}
	if got != "123" {
		t.Fatalf("profile order = %s, want 123", got)
	}
}

func TestOfficialMutationTargetsNeedAValidID(t *testing.T) {
	api := &officialReadAPI{collections: map[string][]map[string]any{
		client.OfficialPath("sites", officialSiteID, "networks"):           {{"id": "not-a-uuid", "name": "Lab"}},
		client.OfficialPath("sites", officialSiteID, "wifi", "broadcasts"): {{"id": "not-a-uuid", "name": "Lab"}},
	}}
	_, _, networkErr := domain.NewNetworkService(api).Delete(context.Background(), "Lab")
	_, _, wlanErr := domain.NewWlanService(api).Delete(context.Background(), "Lab")
	for label, err := range map[string]error{"network": networkErr, "WLAN": wlanErr} {
		if want := "conflict: official " + label + " target has an invalid ID"; !apperr.Is(err, apperr.Conflict) || err.Error() != want {
			t.Errorf("%s: error = %v, want %q", label, err, want)
		}
	}
}
