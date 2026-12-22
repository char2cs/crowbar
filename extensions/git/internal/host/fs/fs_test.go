package fs_test

import (
	"errors"
	"testing"

	dep "github.com/char2cs/crowbar/extensions/git/internal/merge/dep"
	source "github.com/char2cs/crowbar/extensions/git/internal/side/source"

	cliport "github.com/char2cs/crowbar/extensions/git/internal/cli/port"
	fsfake "github.com/char2cs/crowbar/extensions/git/internal/fake/host/fs"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

func requireKind(
	t *testing.T,
	err error,
	want problem.ErrorKind,
) {
	t.Helper()
	var failure problem.Error
	if !errors.As(err, &failure) || failure.Kind != want {
		t.Fatalf("got %v, want kind %s", err, want)
	}
}

func TestNewServesTheCliFiles(t *testing.T) {
	files, origin, _ := fsfake.NewFiles()
	if err := origin.Write("/repo/.git/index.lock", nil); err != nil {
		t.Fatal(err)
	}
	var port cliport.Disk = files
	entry, err := port.Stat("/repo/.git/index.lock")
	if err != nil || entry.ModifiedMs != fsfake.ModifiedMs {
		t.Fatalf("got %+v, %v", entry, err)
	}
	if err := port.Remove("/repo/.git/index.lock"); err != nil {
		t.Fatal(err)
	}
	_, err = port.Stat("/repo/.git/index.lock")
	requireKind(t, err, problem.KindNotFound)
}

func TestNewSatisfiesEveryConsumerPort(t *testing.T) {
	files, _, _ := fsfake.NewFiles()
	var (
		forSide  source.Files = files
		forMerge dep.Files    = files
	)
	if forSide == nil || forMerge == nil {
		t.Fatal("port not satisfied")
	}
}
