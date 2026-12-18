package system

import (
	"errors"

	witfs "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/fs"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	fakefault "github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	fakefs "github.com/char2cs/crowbar/extensions/git/internal/fake/fs"
	"github.com/char2cs/crowbar/extensions/git/internal/host/fs"
	"go.bytecodealliance.org/cm"
)

type (
	tfsReadResult   = cm.Result[witfs.ErrorShape, cm.List[uint8], witfs.Error]
	tfsListResult   = cm.Result[witfs.ErrorShape, cm.List[witfs.Entry], witfs.Error]
	tfsStatResult   = cm.Result[witfs.EntryShape, witfs.Entry, witfs.Error]
	tfsRemoveResult = cm.Result[witfs.Error, struct{}, witfs.Error]
)

func FsTable(source *fakefs.Fs) fs.Imports {
	return fs.Imports{
		Read:   tfsReadOver(source),
		List:   tfsListOver(source),
		Stat:   tfsStatOver(source),
		Remove: tfsRemoveOver(source),
	}
}

func tfsReadOver(source *fakefs.Fs) func(string, uint64, uint32) tfsReadResult {
	return func(
		path string,
		offset uint64,
		length uint32,
	) tfsReadResult {
		data, err := source.Read(path, offset, length)
		if err != nil {
			return cm.Err[tfsReadResult](tfsWitError(err))
		}
		return cm.OK[tfsReadResult](cm.ToList(data))
	}
}

func tfsListOver(source *fakefs.Fs) func(string) tfsListResult {
	return func(path string) tfsListResult {
		entries, err := source.List(path)
		if err != nil {
			return cm.Err[tfsListResult](tfsWitError(err))
		}
		listed := make([]witfs.Entry, 0, len(entries))
		for _, entry := range entries {
			listed = append(listed, tfsWitEntry(entry))
		}
		return cm.OK[tfsListResult](cm.ToList(listed))
	}
}

func tfsStatOver(source *fakefs.Fs) func(string) tfsStatResult {
	return func(path string) tfsStatResult {
		entry, err := source.Stat(path)
		if err != nil {
			return cm.Err[tfsStatResult](tfsWitError(err))
		}
		return cm.OK[tfsStatResult](tfsWitEntry(entry))
	}
}

func tfsRemoveOver(source *fakefs.Fs) func(string, witfs.Depth) tfsRemoveResult {
	return func(
		path string,
		depth witfs.Depth,
	) tfsRemoveResult {
		if err := source.Remove(path, fakefs.Depth(depth)); err != nil {
			return cm.Err[tfsRemoveResult](tfsWitError(err))
		}
		return cm.OK[tfsRemoveResult](struct{}{})
	}
}

func tfsWitEntry(entry fakefs.FsEntry) witfs.Entry {
	return witfs.Entry{Name: entry.Name, Dir: entry.Dir, Size: entry.Size, ModifiedMs: entry.ModifiedMs}
}

func tfsWitError(err error) types.Error {
	var failure fakefault.Error
	if !errors.As(err, &failure) {
		return types.ErrorFailed(err.Error())
	}
	switch failure.Kind {
	case fakefault.KindDeniedRefused:
		return types.ErrorDenied(types.DenialRefused(failure.Message))
	case fakefault.KindDeniedNeedsApproval:
		return types.ErrorDenied(types.DenialNeedsApproval(failure.Message))
	case fakefault.KindUnavailable:
		return types.ErrorUnavailable(failure.Message)
	case fakefault.KindInvalid:
		return types.ErrorInvalid(failure.Message)
	case fakefault.KindNotFound:
		return types.ErrorNotFound(failure.Message)
	case fakefault.KindConflict:
		return types.ErrorConflict(failure.Revision)
	case fakefault.KindTimeout:
		return types.ErrorTimeout()
	case fakefault.KindCancelled:
		return types.ErrorCancelled()
	case fakefault.KindFull:
		return types.ErrorFull()
	}
	return types.ErrorFailed(failure.Message)
}
