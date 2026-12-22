package provision_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/preview"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/provision"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/rig"
)

func TestActionsAndSlotsAreRouted(t *testing.T) {
	r := rig.NewRig(t, fake.NewRepo(t), t.TempDir())
	if !slices.Equal(routeIDs(r.Service.Actions()), []string{"git.new-thread"}) {
		t.Fatalf("actions = %v", routeIDs(r.Service.Actions()))
	}
	if !slices.Equal(routeIDs(r.Service.Slots()), []string{"new-thread.footer"}) {
		t.Fatalf("slots = %v", routeIDs(r.Service.Slots()))
	}
}

func TestRoutedSlotAnswersTheFooter(t *testing.T) {
	r := rig.NewRig(t, fake.NewRepo(t), t.TempDir())
	items, err := r.Service.Slots()[provision.SlotNewThread](invocation.Call{FolderKey: r.RepoKey()})
	if err != nil {
		t.Fatalf("slot: %v", err)
	}
	rig.RequireEqual(t, len(items), 1)
	rig.RequireEqual(t, items[0].Footer.Submit, preview.SubmitAction)
}

func TestRoutedNewThreadRefusesAnUnknownDestination(t *testing.T) {
	r := rig.NewRig(t, fake.NewRepo(t), t.TempDir())
	_, err := r.Service.Actions()[preview.SubmitAction](r.Call(), `{"where":"nowhere"}`)
	rig.RequireKind(t, err, problem.KindInvalid)
}

func routeIDs[F any](routes map[string]F) (ids []string) {
	for id := range routes {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids
}
