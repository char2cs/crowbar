package point_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/testkit"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/point"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/world"
)

func TestAll_NameEveryDurableWriteOfTheList(t *testing.T) {
	var names []string
	for _, site := range point.All(world.Config{}) {
		names = append(names, site.Name)
	}
	require.ElementsMatch(t, []string{
		"new thread",
		"new thread, refused",
		"new thread, owner upsert to move",
		"delete of a pending thread, delete to cancel",
		"branch-out",
		"thread move",
		"Delete Space",
		"Delete Repo",
		"Discard",
		"migrate",
		"install",
		"update",
		"disable",
		"uninstall",
	}, names)
}

func TestMain(m *testing.M) {
	os.Exit(testkit.Main(m))
}
