package provision_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/provision"
)

func TestActionsAndSlotsAreRouted(t *testing.T) {
	r := newRig(t)
	if !slices.Equal(routeIDs(r.service.Actions()), []string{"git.new-thread"}) {
		t.Fatalf("actions = %v", routeIDs(r.service.Actions()))
	}
	if !slices.Equal(routeIDs(r.service.Slots()), []string{"new-thread.footer"}) {
		t.Fatalf("slots = %v", routeIDs(r.service.Slots()))
	}
}

func TestRoutedSlotAnswersTheFooter(t *testing.T) {
	r := newRig(t)
	items, err := r.service.Slots()[provision.SlotNewThread](guest.Call{FolderKey: r.repoKey()})
	if err != nil {
		t.Fatalf("slot: %v", err)
	}
	requireEqual(t, len(items), 1)
	requireEqual(t, items[0].Footer.Submit, provision.ActionNewThread)
}

func TestRoutedNewThreadRefusesAnUnknownDestination(t *testing.T) {
	r := newRig(t)
	_, err := r.service.Actions()[provision.ActionNewThread](r.call(), `{"where":"nowhere"}`)
	requireKind(t, err, guest.KindInvalid)
}

func routeIDs[F any](routes map[string]F) (ids []string) {
	for id := range routes {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids
}
