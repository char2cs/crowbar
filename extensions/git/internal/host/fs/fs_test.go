package fs_test

import (
	"errors"
	"testing"
	"time"

	witfs "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/fs"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/cli/file"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/clock"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	fakefs "github.com/char2cs/crowbar/extensions/git/internal/fake/fs"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/host/fs"
	"github.com/char2cs/crowbar/extensions/git/internal/merge"
	"github.com/char2cs/crowbar/extensions/git/internal/side"
	"go.bytecodealliance.org/cm"
)

type (
	readResult   = cm.Result[witfs.ErrorShape, cm.List[uint8], witfs.Error]
	listResult   = cm.Result[witfs.ErrorShape, cm.List[witfs.Entry], witfs.Error]
	statResult   = cm.Result[witfs.EntryShape, witfs.Entry, witfs.Error]
	removeResult = cm.Result[witfs.Error, struct{}, witfs.Error]
)

const modifiedMs = 1700000000000

func tableOver(source *fakefs.Fs) fs.Imports {
	return fs.Imports{
		Read:   readOver(source),
		List:   listOver(source),
		Stat:   statOver(source),
		Remove: removeOver(source),
	}
}

func readOver(source *fakefs.Fs) func(string, uint64, uint32) readResult {
	return func(
		path string,
		offset uint64,
		length uint32,
	) readResult {
		data, err := source.Read(path, offset, length)
		if err != nil {
			return cm.Err[readResult](witError(err))
		}
		return cm.OK[readResult](cm.ToList(data))
	}
}

func listOver(source *fakefs.Fs) func(string) listResult {
	return func(path string) listResult {
		entries, err := source.List(path)
		if err != nil {
			return cm.Err[listResult](witError(err))
		}
		listed := make([]witfs.Entry, 0, len(entries))
		for _, entry := range entries {
			listed = append(listed, witEntry(entry))
		}
		return cm.OK[listResult](cm.ToList(listed))
	}
}

func statOver(source *fakefs.Fs) func(string) statResult {
	return func(path string) statResult {
		entry, err := source.Stat(path)
		if err != nil {
			return cm.Err[statResult](witError(err))
		}
		return cm.OK[statResult](witEntry(entry))
	}
}

func removeOver(source *fakefs.Fs) func(string, witfs.Depth) removeResult {
	return func(
		path string,
		depth witfs.Depth,
	) removeResult {
		if err := source.Remove(path, fakefs.Depth(depth)); err != nil {
			return cm.Err[removeResult](witError(err))
		}
		return cm.OK[removeResult](struct{}{})
	}
}

func witEntry(entry fakefs.FsEntry) witfs.Entry {
	return witfs.Entry{Name: entry.Name, Dir: entry.Dir, Size: entry.Size, ModifiedMs: entry.ModifiedMs}
}

func witError(err error) types.Error {
	var failure fault.Error
	if !errors.As(err, &failure) {
		return types.ErrorFailed(err.Error())
	}
	switch failure.Kind {
	case fault.KindDeniedRefused:
		return types.ErrorDenied(types.DenialRefused(failure.Message))
	case fault.KindDeniedNeedsApproval:
		return types.ErrorDenied(types.DenialNeedsApproval(failure.Message))
	case fault.KindUnavailable:
		return types.ErrorUnavailable(failure.Message)
	case fault.KindInvalid:
		return types.ErrorInvalid(failure.Message)
	case fault.KindNotFound:
		return types.ErrorNotFound(failure.Message)
	case fault.KindConflict:
		return types.ErrorConflict(failure.Revision)
	case fault.KindTimeout:
		return types.ErrorTimeout()
	case fault.KindCancelled:
		return types.ErrorCancelled()
	case fault.KindFull:
		return types.ErrorFull()
	}
	return types.ErrorFailed(failure.Message)
}

func newFiles(t *testing.T) (
	files fs.Files,
	source *fakefs.Fs,
	faults *fault.Faults,
) {
	t.Helper()
	faults = fault.NewFaults()
	source = fakefs.NewFs(faults, clock.NewClock(time.UnixMilli(modifiedMs)))
	return fs.New(tableOver(source)), source, faults
}

func requireKind(
	t *testing.T,
	err error,
	want guest.ErrorKind,
) {
	t.Helper()
	var failure guest.Error
	if !errors.As(err, &failure) || failure.Kind != want {
		t.Fatalf("got %v, want kind %s", err, want)
	}
}

func TestNewServesTheCliFiles(t *testing.T) {
	files, source, _ := newFiles(t)
	if err := source.Write("/repo/.git/index.lock", nil); err != nil {
		t.Fatal(err)
	}
	var port file.Files = files
	entry, err := port.Stat("/repo/.git/index.lock")
	if err != nil || entry.ModifiedMs != modifiedMs {
		t.Fatalf("got %+v, %v", entry, err)
	}
	if err := port.Remove("/repo/.git/index.lock"); err != nil {
		t.Fatal(err)
	}
	_, err = port.Stat("/repo/.git/index.lock")
	requireKind(t, err, guest.KindNotFound)
}

func TestNewSatisfiesEveryConsumerPort(t *testing.T) {
	files, _, _ := newFiles(t)
	var (
		forSide  side.Files  = files
		forMerge merge.Files = files
	)
	if forSide == nil || forMerge == nil {
		t.Fatal("port not satisfied")
	}
}
