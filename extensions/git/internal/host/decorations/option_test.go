package decoration_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	decoration "github.com/char2cs/crowbar/extensions/git/internal/host/decorations"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
)

func TestOptionalFieldsAreAbsentWhenEmpty(t *testing.T) {
	source := fake.NewDecorations(fake.NewFaults())
	requireEqual(t, decoration.NewBadges(tableOf(source)).Set("f1", []lock.Badge{{}}), nil)
	stored := source.Get(fake.Target{Kind: fake.TargetFolder, ID: "f1"}, "row.badges")
	requireEqual(t, stored[0].Badge.Icon, (*string)(nil))
	requireEqual(t, stored[0].Badge.Text, (*string)(nil))
}

func TestOptionalFieldsArePresentWhenSet(t *testing.T) {
	source := fake.NewDecorations(fake.NewFaults())
	icon := "lock-fill"
	requireEqual(t, decoration.NewBadges(tableOf(source)).Set("f1", []lock.Badge{{Icon: icon}}), nil)
	stored := source.Get(fake.Target{Kind: fake.TargetFolder, ID: "f1"}, "row.badges")
	requireEqual(t, stored[0].Badge.Icon, &icon)
}
