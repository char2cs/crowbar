package rootfix

import (
	"errors"
	"testing"
	"time"

	"go.bytecodealliance.org/cm"

	witfs "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/fs"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/host/fs"
	"github.com/char2cs/crowbar/extensions/git/internal/host/fs/entry"
)

type (
	readResult   = cm.Result[witfs.ErrorShape, cm.List[uint8], witfs.Error]
	listResult   = cm.Result[witfs.ErrorShape, cm.List[witfs.Entry], witfs.Error]
	statResult   = cm.Result[witfs.EntryShape, witfs.Entry, witfs.Error]
	removeResult = cm.Result[witfs.Error, struct{}, witfs.Error]
)

const ModifiedMs = 1700000000000

func tableOver(source *fake.Fs) fs.Imports {
	return fs.Imports{
		Read:   readOver(source),
		List:   listOver(source),
		Stat:   statOver(source),
		Remove: removeOver(source),
	}
}

func readOver(source *fake.Fs) func(string, uint64, uint32) readResult {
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

func listOver(source *fake.Fs) func(string) listResult {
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

func statOver(source *fake.Fs) func(string) statResult {
	return func(path string) statResult {
		entry, err := source.Stat(path)
		if err != nil {
			return cm.Err[statResult](witError(err))
		}
		return cm.OK[statResult](witEntry(entry))
	}
}

func removeOver(source *fake.Fs) func(string, witfs.Depth) removeResult {
	return func(
		path string,
		depth witfs.Depth,
	) removeResult {
		if err := source.Remove(path, fake.Depth(depth)); err != nil {
			return cm.Err[removeResult](witError(err))
		}
		return cm.OK[removeResult](struct{}{})
	}
}

func witEntry(entry fake.FsEntry) witfs.Entry {
	return witfs.Entry{Name: entry.Name, Dir: entry.Dir, Size: entry.Size, ModifiedMs: entry.ModifiedMs}
}

func witError(err error) types.Error {
	var failure fake.Error
	if !errors.As(err, &failure) {
		return types.ErrorFailed(err.Error())
	}
	switch failure.Kind {
	case fake.KindDeniedRefused:
		return types.ErrorDenied(types.DenialRefused(failure.Message))
	case fake.KindDeniedNeedsApproval:
		return types.ErrorDenied(types.DenialNeedsApproval(failure.Message))
	case fake.KindUnavailable:
		return types.ErrorUnavailable(failure.Message)
	case fake.KindInvalid:
		return types.ErrorInvalid(failure.Message)
	case fake.KindNotFound:
		return types.ErrorNotFound(failure.Message)
	case fake.KindConflict:
		return types.ErrorConflict(failure.Revision)
	case fake.KindTimeout:
		return types.ErrorTimeout()
	case fake.KindCancelled:
		return types.ErrorCancelled()
	case fake.KindFull:
		return types.ErrorFull()
	}
	return types.ErrorFailed(failure.Message)
}

func NewFiles(t *testing.T) (
	files entry.Files,
	source *fake.Fs,
	faults *fake.Faults,
) {
	t.Helper()
	faults = fake.NewFaults()
	source = fake.NewFs(faults, fake.NewClock(time.UnixMilli(ModifiedMs)))
	return fs.New(tableOver(source)), source, faults
}
