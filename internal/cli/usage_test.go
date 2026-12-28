package cli

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/noahjenkins/unifi-cli/internal/authstore"
	"github.com/noahjenkins/unifi-cli/internal/client"
	"github.com/noahjenkins/unifi-cli/internal/config"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// executeForTest runs the CLI as main does and returns what it wrote. It keeps
// every command away from the real profiles, saved keys and controllers.
func executeForTest(t *testing.T, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	oldArgs, oldProfiles, oldAuth, oldClient := os.Args, newProfileStore, newAuthStore, newRuntimeClient
	defer func() {
		os.Args, newProfileStore, newAuthStore, newRuntimeClient = oldArgs, oldProfiles, oldAuth, oldClient
	}()
	configHome := t.TempDir()
	newProfileStore = func() *config.ProfileStore {
		return config.NewProfileStore(config.ProfileOptions{ConfigHome: configHome})
	}
	newAuthStore = func() authstore.Store {
		t.Error("command opened the credential store")
		return nil
	}
	newRuntimeClient = func(config.Config) (*client.Client, error) {
		return nil, errors.New("command created a controller client")
	}
	os.Args = append([]string{"unifi"}, args...)
	stdout, stderr, _ = captureProcessOutput(t, func() error {
		code = Execute()
		return nil
	})
	return stdout, stderr, code
}

func TestUsageErrorsAreReported(t *testing.T) {
	tests := []struct {
		name             string
		args             []string
		resource, action string
		want             string
	}{
		{"unknown command", []string{"bogus"}, "unifi", "usage", "unknown command"},
		{"misspelled command", []string{"devcie"}, "unifi", "usage", "did you mean: device"},
		{"unknown root flag", []string{"--nosuchflag"}, "unifi", "usage", "unknown flag: --nosuchflag"},
		{"unknown command flag", []string{"device", "list", "--nosuchflag"}, "device", "list", "unknown flag: --nosuchflag"},
		{"missing argument", []string{"device", "get"}, "device", "get", "accepts 1 arg(s), received 0"},
		{"missing required flag", []string{"device", "rename", "x"}, "device", "rename", `required flag(s) "name" not set`},
		{"missing flag value", []string{"device", "list", "--site"}, "device", "list", "flag needs an argument: --site"},
		{"exclusive flags", []string{"firewall", "move", "x", "--before", "a", "--after", "b"}, "firewall", "move", "before"},
		{"nested command", []string{"firewall", "zone", "get"}, "firewall", "zone get", "accepts 1 arg(s), received 0"},
		{"nested resource", []string{"switching", "lag", "get"}, "switching_lag", "get", "accepts 1 arg(s), received 0"},
		{"nested resource group", []string{"radius", "profile", "--nosuchflag"}, "radius_profile", "usage", "unknown flag: --nosuchflag"},
		{"command group", []string{"device", "--nosuchflag"}, "device", "usage", "unknown flag: --nosuchflag"},
		{"unknown subcommand", []string{"device", "bogus"}, "device", "usage", "run 'unifi device --help' for usage"},
		{"misspelled subcommand", []string{"device", "lsit"}, "device", "usage", "did you mean: list"},
		{"unknown nested subcommand", []string{"switching", "lag", "bogus"}, "switching_lag", "usage", "unknown command"},
		{"single-word command", []string{"doctor", "extra"}, "doctor", "doctor", "accepts no arguments"},
		{"command validator", []string{"wlan", "create", "extra"}, "wlan", "create", "does not accept positional arguments"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stdout, stderr, code := executeForTest(t, tt.args...)
			if code != 2 || stdout != "" || !strings.Contains(stderr, tt.want) || strings.Count(stderr, "\n") != 1 {
				t.Errorf("text: code %d, stdout %q, stderr %q, want code 2 and one line with %q", code, stdout, stderr, tt.want)
			}

			stdout, stderr, code = executeForTest(t, append(tt.args, "--json")...)
			if tt.name == "missing flag value" { // --json would be the value.
				stdout, stderr, code = executeForTest(t, append([]string{"--json"}, tt.args...)...)
			}
			var document any
			if err := json.Unmarshal([]byte(stdout), &document); err != nil {
				t.Fatalf("JSON output %q: %v", stdout, err)
			}
			assertSchemaV1Document(t, document)
			envelope := document.(map[string]any)
			body, _ := envelope["error"].(map[string]any)
			text, _ := json.Marshal(body)
			if code != 2 || stderr != "" || envelope["resource"] != tt.resource || envelope["action"] != tt.action || body["code"] != "validation_failed" {
				t.Errorf("JSON: code %d, stderr %q, envelope %s", code, stderr, stdout)
			}
			if message := strings.ReplaceAll(string(text), `\"`, `"`); !strings.Contains(message, tt.want) {
				t.Errorf("JSON error = %s, want %q", message, tt.want)
			}
		})
	}
}

func TestUsageErrorsDoNotRepeatStrayValues(t *testing.T) {
	const value = "synthetic-value"
	for _, args := range [][]string{
		{value},
		{value, "--json"},
		{"login", value},
		{"login", "-p" + value},
		{"login", "--file-fallback=" + value},
		{"login", "--=" + value},
		{"device", value},
		{"device", "--json", value},
	} {
		stdout, stderr, code := executeForTest(t, args...)
		if code != 2 || stdout+stderr == "" || strings.Contains(stdout+stderr, value) {
			t.Errorf("%q: code %d, stdout %q, stderr %q", args, code, stdout, stderr)
		}
	}
}

func TestCommandGroupsStillShowHelp(t *testing.T) {
	for _, args := range [][]string{{}, {"device"}, {"device", "--help"}, {"device", "bogus", "--help"}, {"help", "device"}, {"switching", "lag"}} {
		stdout, stderr, code := executeForTest(t, args...)
		if code != 0 || stderr != "" || !strings.Contains(stdout, "Available Commands:") {
			t.Errorf("%q: code %d, stdout %q, stderr %q, want help", args, code, stdout, stderr)
		}
	}
}

func TestCommandErrorsAreReportedOnce(t *testing.T) {
	t.Setenv("UNIFI_CONFIG", "")
	stdout, stderr, code := executeForTest(t, "--config", t.TempDir()+"/missing.yaml", "device", "list")
	if code == 0 || stdout != "" || strings.Count(stderr, "\n") != 1 {
		t.Fatalf("code %d, stdout %q, stderr %q, want one error line", code, stdout, stderr)
	}
}

// Every command must use the same envelope names for a usage error as for its
// own output. A missing configuration file makes each command fail offline.
func TestUsageErrorNamesMatchCommandOutput(t *testing.T) {
	for _, name := range []string{"UNIFI_API_KEY", "UNIFI_CONFIG", "UNIFI_PROFILE", "UNIFI_HOST"} {
		t.Setenv(name, "")
	}
	missing := filepath.Join(t.TempDir(), "missing.yaml")
	checked := 0
	var visit func(*cobra.Command)
	visit = func(cmd *cobra.Command) {
		for _, child := range cmd.Commands() {
			visit(child)
		}
		if cmd.RunE == nil {
			return
		}
		args := strings.Fields(cmd.CommandPath())[1:]
		for range strings.Count(cmd.Use, "<") {
			args = append(args, "x")
		}
		cmd.Flags().VisitAll(func(flag *pflag.Flag) {
			if flag.Annotations[cobra.BashCompOneRequiredFlag] != nil {
				args = append(args, "--"+flag.Name+"=1")
			}
		})
		stdout, stderr, _ := executeForTest(t, append(args, "--json", "--config", missing)...)
		var envelope struct{ Resource, Action string }
		if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
			t.Errorf("%q: stdout %q, stderr %q: %v", args, stdout, stderr, err)
			return
		}
		resource, action := envelopeNames(cmd)
		if envelope.Resource != resource || envelope.Action != action {
			t.Errorf("%q: output uses %q %q, usage errors use %q %q", args, envelope.Resource, envelope.Action, resource, action)
		}
		checked++
	}
	visit(NewRoot())
	if checked < 50 {
		t.Fatalf("checked %d commands, want every command", checked)
	}
}
