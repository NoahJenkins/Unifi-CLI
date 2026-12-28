package releasepipeline_test

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestDependabotAutoMergeWorkflow(t *testing.T) {
	const path = ".github/workflows/dependabot-auto-merge.yml"
	workflow := readYAMLMap(t, path)
	on := mapValue(t, workflow, "on")
	if _, blocked := on["pull_request_target"]; blocked {
		t.Fatal("auto-merge workflow still triggers on pull_request_target")
	}
	if len(on) != 1 {
		t.Fatalf("triggers = %#v, want only pull_request", on)
	}
	pullRequest := mapValue(t, on, "pull_request")
	if !slices.Equal(stringSliceValue(t, pullRequest, "branches"), []string{"main"}) {
		t.Errorf("pull_request branches = %v", pullRequest["branches"])
	}
	if !slices.Equal(stringSliceValue(t, pullRequest, "types"), []string{"opened", "reopened", "synchronize", "ready_for_review"}) {
		t.Errorf("pull_request types = %v", pullRequest["types"])
	}
	assertWritePermissions(t, workflow)
	concurrency := mapValue(t, workflow, "concurrency")
	if !strings.Contains(fmt.Sprint(concurrency["group"]), "github.event.pull_request.number") {
		t.Errorf("concurrency group = %v", concurrency["group"])
	}
	if cancel, ok := concurrency["cancel-in-progress"].(bool); !ok || !cancel {
		t.Errorf("cancel-in-progress = %#v, want true", concurrency["cancel-in-progress"])
	}

	jobs := mapValue(t, workflow, "jobs")
	if len(jobs) != 1 {
		t.Fatalf("jobs = %d, want 1", len(jobs))
	}
	job := mapValue(t, jobs, "auto-merge")
	if fmt.Sprint(job["runs-on"]) != "ubuntu-latest" {
		t.Errorf("runs-on = %v", job["runs-on"])
	}
	if fmt.Sprint(job["timeout-minutes"]) != "5" {
		t.Errorf("timeout-minutes = %v, want 5", job["timeout-minutes"])
	}
	condition := fmt.Sprint(job["if"])
	for _, want := range []string{
		"github.event.pull_request.user.login == 'dependabot[bot]'",
		"github.event.pull_request.head.repo.full_name == github.repository",
		"github.event.pull_request.base.ref == 'main'",
		"github.event.pull_request.draft == false",
	} {
		if !strings.Contains(condition, want) {
			t.Errorf("job if = %q, missing %q", condition, want)
		}
	}
	// A later push by a maintainer must still run this job. Gating on
	// github.actor would skip the update-type handling below.
	if strings.Contains(condition, "github.actor") {
		t.Errorf("job if gates on github.actor: %q", condition)
	}
	if _, widened := job["permissions"]; widened {
		t.Errorf("job permissions = %#v, want the workflow permissions only", job["permissions"])
	}

	seen := assertFullSHAActions(t, workflow)
	if !seen["dependabot/fetch-metadata"] {
		t.Error("auto-merge workflow missing SHA-pinned dependabot/fetch-metadata")
	}
	text := readWorkflow(t, path)
	if !strings.Contains(text, "pull_request, not pull_request_target") {
		t.Error("auto-merge workflow does not explain why it uses pull_request")
	}
	for _, raw := range jobSteps(t, job) {
		step, ok := raw.(map[string]any)
		if !ok {
			t.Fatalf("step = %#v, want mapping", raw)
		}
		if strings.Contains(fmt.Sprint(step["if"]), "github.actor") {
			t.Errorf("step %q gates on github.actor", step["name"])
		}
	}
	for _, want := range []string{
		"gh pr merge --auto --squash",
		"needs-review",
		"version-update:semver-patch",
		"version-update:semver-minor",
		"version-update:semver-major",
		"github_actions",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("auto-merge workflow missing %q", want)
		}
	}
	for _, forbidden := range []string{
		"DEPENDABOT_METADATA_TOKEN",
		"actions/checkout",
		"PR_BODY",
		"DEPS_JSON",
		"updated-dependencies-json",
		"This update includes a security fix",
		"This is a security update",
	} {
		if strings.Contains(text, forbidden) {
			t.Errorf("auto-merge workflow still treats release-note text as an advisory via %q", forbidden)
		}
	}
	if strings.Contains(text, "--approve") || strings.Contains(text, "pr review") {
		t.Error("auto-merge workflow must not approve pull requests")
	}
	assertGHRepoForGHCommands(t, job)
	if strings.Contains(text, "COPILOT") || strings.Contains(text, "DEPENDABOT_CONTROLLER") {
		t.Error("retired controller is still wired into the auto-merge workflow")
	}
}

func TestPRRepairCallerReadsDefaultBranchPolicy(t *testing.T) {
	const path = ".github/workflows/pr-repair.yml"
	workflow := readYAMLMap(t, path)
	if fmt.Sprint(workflow["name"]) != "PR repair" {
		t.Errorf("name = %v", workflow["name"])
	}
	on := mapValue(t, workflow, "on")
	workflowRun := mapValue(t, on, "workflow_run")
	if !slices.Equal(stringSliceValue(t, workflowRun, "workflows"), []string{"CI"}) {
		t.Errorf("workflow_run workflows = %v", workflowRun["workflows"])
	}
	if _, ok := on["workflow_dispatch"]; !ok {
		t.Error("workflow must allow manual dispatch")
	}
	pullRequest := mapValue(t, on, "pull_request")
	if !slices.Equal(stringSliceValue(t, pullRequest, "paths"), []string{".github/pr-repair.json", ".github/workflows/pr-repair.yml"}) {
		t.Errorf("pull_request paths = %v", pullRequest["paths"])
	}
	perms, ok := workflow["permissions"].(map[string]any)
	if !ok || len(perms) != 0 {
		t.Errorf("permissions = %#v, want none", workflow["permissions"])
	}

	jobs := mapValue(t, workflow, "jobs")
	preflight := mapValue(t, jobs, "preflight")
	if condition := fmt.Sprint(preflight["if"]); !strings.Contains(condition, "(vars.PR_REPAIR_APP_ID != '' || github.event_name == 'workflow_dispatch')") {
		t.Errorf("preflight if = %q, want no runner while the controller App is not configured", condition)
	}
	plan := mapValue(t, jobs, "plan")
	if fmt.Sprint(plan["needs"]) != "preflight" {
		t.Errorf("plan needs = %v, want preflight so it is skipped with it", plan["needs"])
	}
	if fmt.Sprint(plan["runs-on"]) != "ubuntu-latest" {
		t.Errorf("plan runs-on = %v", plan["runs-on"])
	}
	foundPlan := false
	for _, raw := range jobSteps(t, plan) {
		step, ok := raw.(map[string]any)
		if !ok {
			t.Fatalf("step = %#v, want mapping", raw)
		}
		with, _ := step["with"].(map[string]any)
		if fmt.Sprint(with["mode"]) != "plan" {
			continue
		}
		foundPlan = true
		use := fmt.Sprint(step["uses"])
		name, _, pinned := actionRef(strings.Split(use, " ")[0])
		if !pinned || name != "NoahJenkins/.github/pr-repair" {
			t.Errorf("plan action = %q, want SHA-pinned NoahJenkins/.github/pr-repair", use)
		}
	}
	if !foundPlan {
		t.Error("plan job does not call the shared action with mode plan")
	}
	if !assertFullSHAActions(t, workflow)["NoahJenkins/.github/pr-repair"] {
		t.Error("pr-repair workflow missing SHA-pinned NoahJenkins/.github/pr-repair")
	}

	policy := readPRRepairPolicy(t)
	if policy.Version != 1 {
		t.Errorf("version = %d, want 1", policy.Version)
	}
	if !slices.Equal(policy.CI.RequiredChecks, []string{"ci"}) {
		t.Errorf("requiredChecks = %v, want the ci aggregate", policy.CI.RequiredChecks)
	}
	updates := policy.Eligibility.Updates
	if updates["go_modules"] != "non-major" || updates["github_actions"] != "all" {
		t.Errorf("eligibility.updates = %v", updates)
	}
	if !regexp.MustCompile(`^golang:1\.27\.[0-9]+-bookworm@sha256:[0-9a-f]{64}$`).MatchString(policy.Validation.Image) {
		t.Errorf("validation.image = %q, want a digest-pinned Go 1.27 bookworm image", policy.Validation.Image)
	}
	if !slices.Equal(policy.Validation.Commands, []string{"go vet ./...", "go test ./..."}) {
		t.Errorf("validation.commands = %v", policy.Validation.Commands)
	}
}

type prRepairPolicy struct {
	Version int `json:"version"`
	CI      struct {
		RequiredChecks []string `json:"requiredChecks"`
	} `json:"ci"`
	Eligibility struct {
		Updates map[string]string `json:"updates"`
	} `json:"eligibility"`
	Validation struct {
		Image    string   `json:"image"`
		Commands []string `json:"commands"`
	} `json:"validation"`
}

func readPRRepairPolicy(t *testing.T) prRepairPolicy {
	t.Helper()
	data, err := os.ReadFile(".github/pr-repair.json")
	if err != nil {
		t.Fatal(err)
	}
	var policy prRepairPolicy
	if err := json.Unmarshal(data, &policy); err != nil {
		t.Fatalf("parse policy: %v", err)
	}
	return policy
}

func assertGHRepoForGHCommands(t *testing.T, job map[string]any) {
	t.Helper()
	saw := false
	for _, raw := range jobSteps(t, job) {
		step, ok := raw.(map[string]any)
		if !ok {
			t.Fatalf("step = %#v, want mapping", raw)
		}
		script, _ := step["run"].(string)
		if !strings.Contains(script, "gh ") {
			continue
		}
		saw = true
		env, _ := step["env"].(map[string]any)
		if fmt.Sprint(env["GH_REPO"]) != "${{ github.repository }}" {
			t.Errorf("step %q runs gh without GH_REPO ${{ github.repository }}: %#v", step["name"], env)
		}
	}
	if !saw {
		t.Error("auto-merge job has no gh command to bind to GH_REPO")
	}
}

func assertWritePermissions(t *testing.T, workflow map[string]any) {
	t.Helper()
	perms := mapValue(t, workflow, "permissions")
	if len(perms) != 2 || fmt.Sprint(perms["contents"]) != "write" || fmt.Sprint(perms["pull-requests"]) != "write" {
		t.Errorf("permissions = %v, want contents and pull-requests write", perms)
	}
}

func assertFullSHAActions(t *testing.T, workflow map[string]any) map[string]bool {
	t.Helper()
	seen := map[string]bool{}
	for _, use := range allUses(workflow) {
		name, _, ok := actionRef(use)
		if !ok {
			t.Errorf("action is not pinned to a full immutable SHA: %q", use)
			continue
		}
		seen[name] = true
	}
	if len(seen) == 0 {
		t.Error("workflow has no actions")
	}
	return seen
}

func readWorkflow(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
