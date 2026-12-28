package releasepipeline_test

import (
	"os"
	"testing"

	"github.com/noahjenkins/unifi-cli/internal/testenv"
)

func TestMain(m *testing.M) {
	testenv.ClearController()
	os.Exit(m.Run())
}

// The documented live smoke run exports controller settings before its unit
// test stage (UNIFI_IT=1 ./scripts/smoke.sh). Unit tests must not inherit them.
func TestUnitTestsIgnoreOperatorControllerEnvironment(t *testing.T) {
	testenv.RequireIsolated(t)
}
