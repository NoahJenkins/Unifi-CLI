package cli

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// executeForTest runs the CLI as main does and returns what it wrote.
func executeForTest(t *testing.T, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	oldArgs := os.Args
	defer func() { os.Args = oldArgs }()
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
		{"unknown command", []string{"bogus"}, "unifi", "usage", `unknown command "bogus"`},
		{"misspelled command", []string{"devcie"}, "unifi", "usage", "did you mean: device"},
		{"unknown root flag", []string{"--nosuchflag"}, "unifi", "usage", "unknown flag: --nosuchflag"},
		{"unknown command flag", []string{"device", "list", "--nosuchflag"}, "device", "list", "unknown flag: --nosuchflag"},
		{"missing argument", []string{"device", "get"}, "device", "get", "accepts 1 arg(s), received 0"},
		{"missing required flag", []string{"device", "rename", "x"}, "device", "rename", `required flag(s) "name" not set`},
		{"missing flag value", []string{"device", "list", "--site"}, "device", "list", "flag needs an argument: --site"},
		{"exclusive flags", []string{"firewall", "move", "x", "--before", "a", "--after", "b"}, "firewall", "move", "before"},
		{"nested command", []string{"firewall", "zone", "get"}, "firewall", "zone get", "accepts 1 arg(s), received 0"},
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
		{"login", value},
		{"login", "-p" + value},
		{"login", "--file-fallback=" + value},
		{"login", "--=" + value},
	} {
		stdout, stderr, code := executeForTest(t, args...)
		if code != 2 || stderr == "" || strings.Contains(stdout+stderr, value) {
			t.Errorf("%q: code %d, stdout %q, stderr %q", args, code, stdout, stderr)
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
