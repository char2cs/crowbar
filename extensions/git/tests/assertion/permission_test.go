package assertion_test

import (
	"os"
	"runtime"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/tests/assertion"
)

func TestRequirePermissionEnforcementSkipsOnlyWherePermissionsAreNotEnforced(t *testing.T) {
	reached := false

	t.Run("guarded", func(t *testing.T) {
		assertion.RequirePermissionEnforcement(t)
		reached = true
	})

	enforced := runtime.GOOS != "windows" && os.Geteuid() != 0
	if reached != enforced {
		t.Fatalf("reached = %v, want %v", reached, enforced)
	}
}
