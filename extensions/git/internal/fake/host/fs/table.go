package fsfake

import (
	"time"

	"go.bytecodealliance.org/cm"

	witfs "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/fs"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/clock"
	domainfault "github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	domainfs "github.com/char2cs/crowbar/extensions/git/internal/fake/fs"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/host/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/host/fs"
)

type (
	readResult   = cm.Result[witfs.ErrorShape, cm.List[uint8], witfs.Error]
	listResult   = cm.Result[witfs.ErrorShape, cm.List[witfs.Entry], witfs.Error]
	statResult   = cm.Result[witfs.EntryShape, witfs.Entry, witfs.Error]
	removeResult = cm.Result[witfs.Error, struct{}, witfs.Error]
)

const ModifiedMs = 1700000000000

func TableOver(source *domainfs.Fs) fs.Imports {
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
			return cm.Err[readResult](fault.Wire(err))
		}
		return cm.OK[readResult](cm.ToList(data))
	}
}

func listOver(source *domainfs.Fs) func(string) listResult {
	return func(path string) listResult {
		entries, err := source.List(path)
		if err != nil {
			return cm.Err[listResult](fault.Wire(err))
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
			return cm.Err[statResult](fault.Wire(err))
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
			return cm.Err[removeResult](fault.Wire(err))
		}
		return cm.OK[removeResult](struct{}{})
	}
}

func witEntry(entry domainfs.FsEntry) witfs.Entry {
	return witfs.Entry{Name: entry.Name, Dir: entry.Dir, Size: entry.Size, ModifiedMs: entry.ModifiedMs}
}

func NewFiles() (
	files fs.Files,
	source *domainfs.Fs,
	faults *domainfault.Faults,
) {
	faults = domainfault.NewFaults()
	source = domainfs.NewFs(faults, clock.New(time.UnixMilli(ModifiedMs)))
	return fs.New(TableOver(source)), source, faults
}
