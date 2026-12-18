package testkit_test

import (
	"os"
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/testkit"
)

func TestMain(m *testing.M) {
	os.Exit(testkit.Main(m))
}
