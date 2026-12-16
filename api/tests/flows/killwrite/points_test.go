package killwrite_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite"
)

func TestPoints_NameEveryDurableWriteOfTheList(t *testing.T) {
	var names []string
	for _, point := range killwrite.Points(killwrite.Config{}) {
		names = append(names, point.Name)
	}
	require.ElementsMatch(t, []string{
		"new thread",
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
