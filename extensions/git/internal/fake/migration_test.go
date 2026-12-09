package fake_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
)

func TestMigrationHandoff(t *testing.T) {
	faults := fake.NewFaults()
	migration := fake.NewMigration(faults)
	empty, err := migration.Handoff()
	requireNoError(t, err)
	requireEqual(t, len(empty), 0)
	entry := fake.HandoffEntry{Name: "review/threads", Data: []byte("[]")}
	migration.Provide(entry)
	got, err := migration.Handoff()
	requireNoError(t, err)
	requireEqual(t, got, []fake.HandoffEntry{entry})
	faults.Inject(fake.CallMigrationHandoff, fake.NewError(fake.KindUnavailable, "no handoff"), 1)
	_, err = migration.Handoff()
	requireKind(t, err, fake.KindUnavailable)
}
