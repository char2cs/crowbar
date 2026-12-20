package fs

import (
	"errors"

	witfs "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/fs"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	fakefault "github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	hostfs "github.com/char2cs/crowbar/extensions/git/internal/host/fs"
	"go.bytecodealliance.org/cm"
)

func Table(source *Fs) hostfs.Imports {
	return hostfs.Imports{
		Read:   tfsReadOver(source),
		List:   tfsListOver(source),
		Stat:   tfsStatOver(source),
		Remove: tfsRemoveOver(source),
	}
}

func tfsReadOver(source *Fs) func(string, uint64, uint32) cm.Result[witfs.ErrorShape, cm.List[uint8], witfs.Error] {
	return func(
		path string,
		offset uint64,
		length uint32,
	) cm.Result[witfs.ErrorShape, cm.List[uint8], witfs.Error] {
		data, err := source.Read(path, offset, length)
		if err != nil {
			return cm.Err[cm.Result[witfs.ErrorShape, cm.List[uint8], witfs.Error]](tfsWitError(err))
		}
		return cm.OK[cm.Result[witfs.ErrorShape, cm.List[uint8], witfs.Error]](cm.ToList(data))
	}
}

func tfsListOver(source *Fs) func(string) cm.Result[witfs.ErrorShape, cm.List[witfs.Entry], witfs.Error] {
	return func(path string) cm.Result[witfs.ErrorShape, cm.List[witfs.Entry], witfs.Error] {
		entries, err := source.List(path)
		if err != nil {
			return cm.Err[cm.Result[witfs.ErrorShape, cm.List[witfs.Entry], witfs.Error]](tfsWitError(err))
		}
		listed := make([]witfs.Entry, 0, len(entries))
		for _, entry := range entries {
			listed = append(listed, tfsWitEntry(entry))
		}
		return cm.OK[cm.Result[witfs.ErrorShape, cm.List[witfs.Entry], witfs.Error]](cm.ToList(listed))
	}
}

func tfsStatOver(source *Fs) func(string) cm.Result[witfs.EntryShape, witfs.Entry, witfs.Error] {
	return func(path string) cm.Result[witfs.EntryShape, witfs.Entry, witfs.Error] {
		entry, err := source.Stat(path)
		if err != nil {
			return cm.Err[cm.Result[witfs.EntryShape, witfs.Entry, witfs.Error]](tfsWitError(err))
		}
		return cm.OK[cm.Result[witfs.EntryShape, witfs.Entry, witfs.Error]](tfsWitEntry(entry))
	}
}

func tfsRemoveOver(source *Fs) func(string, witfs.Depth) cm.Result[witfs.Error, struct{}, witfs.Error] {
	return func(
		path string,
		depth witfs.Depth,
	) cm.Result[witfs.Error, struct{}, witfs.Error] {
		if err := source.Remove(path, Depth(depth)); err != nil {
			return cm.Err[cm.Result[witfs.Error, struct{}, witfs.Error]](tfsWitError(err))
		}
		return cm.OK[cm.Result[witfs.Error, struct{}, witfs.Error]](struct{}{})
	}
}

func tfsWitEntry(entry Entry) witfs.Entry {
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
