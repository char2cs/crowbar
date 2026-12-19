package migration_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/expect"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	fakemigration "github.com/char2cs/crowbar/extensions/git/internal/fake/migration"
)

func TestMigrationHandoff(t *testing.T) {
	faults := fault.NewFaults()
	migration := fakemigration.NewMigration(faults)
	empty, err := migration.Handoff()
	expect.NoError(t, err)
	expect.Equal(t, len(empty), 0)
	entry := fakemigration.HandoffEntry{Name: "review/threads", Data: []byte("[]")}
	migration.Provide(entry)
	got, err := migration.Handoff()
	expect.NoError(t, err)
	expect.Equal(t, got, []fakemigration.HandoffEntry{entry})
	faults.Inject(fault.CallMigrationHandoff, fault.NewError(fault.KindUnavailable, "no handoff"), 1)
	_, err = migration.Handoff()
	expect.Kind(t, err, fault.KindUnavailable)
}
