package cli

import "github.com/noahjenkins/unifi-cli/internal/plan"

// task7MutationRisk is the exhaustive approved risk table for the remaining
// controller mutations. Keys are the frozen resource/action envelope values.
var task7MutationRisk = map[string]plan.RiskClass{
	"device rename": plan.Routine, "device locate": plan.Routine, "device adopt": plan.Routine,
	"client reconnect": plan.Routine, "client block": plan.Routine, "client unblock": plan.Routine,
	"network create": plan.Routine, "wlan create": plan.Routine,
	"wlan update": plan.Routine, "wlan enable": plan.Routine, "wlan disable": plan.Routine,
	"device restart": plan.HighImpact, "device upgrade": plan.HighImpact,
	"client fixed-ip set": plan.HighImpact, "client fixed-ip clear": plan.HighImpact,
	"network update": plan.HighImpact, "port update": plan.HighImpact, "dns resolvers set": plan.HighImpact,
	"device forget": plan.Destructive, "network delete": plan.Destructive, "wlan delete": plan.Destructive,
}

// task7MutationPolicy returns the risk of a mutation and whether it is
// experimental. Every mutation in the table is.
func task7MutationPolicy(resource, action string) (plan.RiskClass, bool) {
	risk, listed := task7MutationRisk[resource+" "+action]
	return risk, listed
}
