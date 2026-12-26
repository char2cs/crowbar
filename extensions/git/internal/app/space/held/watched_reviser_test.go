package held_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/app/space/held"
	spec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
)

func (*storedFolders) SetIgnorePatterns(
	string,
	string,
	[]string,
) error {
	return nil
}

func (*storedFolders) SetState(
	string,
	string,
	spec.State,
) error {
	return nil
}

func (*storedFolders) Move(
	string,
	string,
	string,
) error {
	return nil
}

func (*storedFolders) Relabel(
	string,
	string,
	string,
) error {
	return nil
}

func ignorePatterns(
	folders *held.Folders,
	source *storedFolders,
) error {
	return folders.WatchReviser(source).SetIgnorePatterns("s1", "k", nil)
}

func setState(
	folders *held.Folders,
	source *storedFolders,
) error {
	return folders.WatchReviser(source).SetState("s1", "k", spec.State{})
}

func move(
	folders *held.Folders,
	source *storedFolders,
) error {
	return folders.WatchReviser(source).Move("s1", "k", "p")
}

func relabel(
	folders *held.Folders,
	source *storedFolders,
) error {
	return folders.WatchReviser(source).Relabel("s1", "k", "l")
}

func TestAFolderRevisedDropsTheHeldListingOfItsSpace(t *testing.T) {
	cases := []writeCase{
		{name: "ignore patterns", write: ignorePatterns},
		{name: "state", write: setState},
		{name: "move", write: move},
		{name: "relabel", write: relabel},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
