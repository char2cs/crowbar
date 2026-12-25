package held_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/app/space/held"
)

func TestAListingTheOperationMadeIsNotAskedForAgain(t *testing.T) {
	source, other := &countedFolders{}, &countedFolders{}
	folders := held.New(source)

	list(t, folders.Watch(other))
	list(t, folders.Watch(other))
	list(t, folders)

	if other.asked != 2 || source.asked != 0 {
		t.Fatalf("watched %d, own %d", other.asked, source.asked)
	}
}
