package fs_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli/file"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host/fs/internal/fixture/rootfix"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/dep"
	"github.com/char2cs/crowbar/extensions/git/internal/side"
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
	files, source, _ := rootfix.NewFiles(t)
	if err := source.Write("/repo/.git/index.lock", nil); err != nil {
		t.Fatal(err)
	}
	var port file.Files = files
	entry, err := port.Stat("/repo/.git/index.lock")
	if err != nil || entry.ModifiedMs != rootfix.ModifiedMs {
		t.Fatalf("got %+v, %v", entry, err)
	}
	if err := port.Remove("/repo/.git/index.lock"); err != nil {
		t.Fatal(err)
	}
	_, err = port.Stat("/repo/.git/index.lock")
	requireKind(t, err, problem.KindNotFound)
}

func TestNewSatisfiesEveryConsumerPort(t *testing.T) {
	files, _, _ := rootfix.NewFiles(t)
	var (
		forSide  side.Files = files
		forMerge dep.Files  = files
	)
	if forSide == nil || forMerge == nil {
		t.Fatal("port not satisfied")
	}
}
