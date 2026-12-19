package rootfix

import (
	"errors"
	"testing"
	"time"

	"go.bytecodealliance.org/cm"

	witfs "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/fs"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/clock"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	domainfs "github.com/char2cs/crowbar/extensions/git/internal/fake/fs"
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

func tableOver(source *domainfs.Fs) fs.Imports {
	return fs.Imports{
		Read:   readOver(source),
		List:   listOver(source),
		Stat:   statOver(source),
		Remove: removeOver(source),
	}
}

func readOver(source *domainfs.Fs) func(string, uint64, uint32) readResult {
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

func listOver(source *domainfs.Fs) func(string) listResult {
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

func statOver(source *domainfs.Fs) func(string) statResult {
	return func(path string) statResult {
		entry, err := source.Stat(path)
		if err != nil {
			return cm.Err[statResult](witError(err))
		}
		return cm.OK[statResult](witEntry(entry))
	}
}

func removeOver(source *domainfs.Fs) func(string, witfs.Depth) removeResult {
	return func(
		path string,
		depth witfs.Depth,
	) removeResult {
		if err := source.Remove(path, domainfs.Depth(depth)); err != nil {
			return cm.Err[removeResult](witError(err))
		}
		return cm.OK[removeResult](struct{}{})
	}
}

func witEntry(entry domainfs.FsEntry) witfs.Entry {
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

func NewFiles(t *testing.T) (
	files entry.Files,
	source *domainfs.Fs,
	faults *fault.Faults,
) {
	t.Helper()
	faults = fault.NewFaults()
	source = domainfs.NewFs(faults, clock.New(time.UnixMilli(ModifiedMs)))
	return fs.New(tableOver(source)), source, faults
}
