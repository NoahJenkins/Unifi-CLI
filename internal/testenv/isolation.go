package testenv

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

const probeVariable = "UNIFI_TESTENV_PROBE"

// operatorEnvironment is what a live smoke run exports before its unit test
// stage. It is a separate list, so dropping a name from controllerVariables
// fails RequireIsolated.
var operatorEnvironment = []string{
	"UNIFI_IT=1",
	"UNIFI_HOST=controller.invalid",
	"UNIFI_PORT=8443",
	"UNIFI_SITE=operator-site",
	"UNIFI_PROFILE=operator-profile",
	"UNIFI_CONFIG=/nonexistent/operator.yaml",
	"UNIFI_INSECURE=1",
	"UNIFI_CA_CERT=/nonexistent/operator-ca.pem",
	"UNIFI_SAFE_MODE=false",
	"UNIFI_TIMEOUT=1s",
	"UNIFI_API_KEY=synthetic-operator-key",
	"UNIFI_USERNAME=operator",
	"UNIFI_PASSWORD=synthetic-operator-password",
}

// RequireIsolated proves that the calling package's TestMain hides operator
// controller settings. It starts the running test binary again with those
// settings exported and selects only the calling test, which then checks that
// none of them reached it.
func RequireIsolated(t *testing.T) {
	t.Helper()
	if os.Getenv(probeVariable) == "1" {
		for _, setting := range operatorEnvironment {
			name, _, _ := strings.Cut(setting, "=")
			if _, ok := os.LookupEnv(name); ok {
				t.Errorf("%s reached the unit tests; call testenv.ClearController from TestMain", name)
			}
		}
		return
	}
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(executable, "-test.v", "-test.run=^"+t.Name()+"$")
	cmd.Env = append(append(os.Environ(), operatorEnvironment...), probeVariable+"=1")
	output, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(output), "--- PASS: "+t.Name()) {
		t.Fatalf("unit tests inherited operator controller settings: %v\n%s", err, output)
	}
}
