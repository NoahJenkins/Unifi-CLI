package cli

import (
	"bytes"
	"reflect"
	"strings"
	"testing"

	"github.com/noahjenkins/unifi-cli/internal/domain"
	"github.com/noahjenkins/unifi-cli/internal/plan"
)

func TestRunTargetedMutationRechecksAndAppliesThePreparedID(t *testing.T) {
	for _, tt := range []struct {
		name    string
		changed bool
		applied []string
		output  string
	}{
		{name: "unchanged", applied: []string{"ap1"}, output: `"ok": true`},
		{name: "changed before apply", changed: true, output: `"code": "conflict"`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			rt := &Runtime{JSON: true, Yes: true, Quiet: true, Site: "default", Out: &out, Err: &out}
			var queries, applied []string
			_ = runTargetedMutation(rt, "device", "restart", "Office", plan.Routine, false,
				func(query string) (plan.Plan, domain.Device, error) {
					queries = append(queries, query)
					before := "connected"
					if tt.changed && len(queries) > 1 {
						before = "offline"
					}
					return plan.Update("device", "ap1", "Office", "restart Office", before, "restarted"), domain.Device{ID: "ap1", Name: "Office"}, nil
				},
				func(target plan.Target) (any, error) {
					applied = append(applied, target.ID())
					return nil, nil
				})
			if want := []string{"Office", "ap1"}; !reflect.DeepEqual(queries, want) {
				t.Errorf("plans were built for %q, want %q", queries, want)
			}
			if !reflect.DeepEqual(applied, tt.applied) {
				t.Errorf("applied to %q, want %q", applied, tt.applied)
			}
			if !strings.Contains(out.String(), tt.output) {
				t.Errorf("output = %s, want %s", out.String(), tt.output)
			}
		})
	}
}
