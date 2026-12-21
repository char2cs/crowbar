package fsfake

import (
	"time"

	entry "github.com/char2cs/crowbar/extensions/git/internal/host/fs/entry"

	"go.bytecodealliance.org/cm"

	witfs "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/fs"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/clock"
	domainfault "github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	domainfs "github.com/char2cs/crowbar/extensions/git/internal/fake/fs"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/host/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/host/fs"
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

func readOver(source *domainfs.Fs) func(string, uint64, uint32) cm.Result[witfs.ErrorShape, cm.List[uint8], witfs.Error] {
	return func(
		path string,
		offset uint64,
		length uint32,
	) cm.Result[witfs.ErrorShape, cm.List[uint8], witfs.Error] {
		data, err := source.Read(path, offset, length)
		if err != nil {
			return cm.Err[cm.Result[witfs.ErrorShape, cm.List[uint8], witfs.Error]](fault.Wire(err))
		}
		return cm.OK[cm.Result[witfs.ErrorShape, cm.List[uint8], witfs.Error]](cm.ToList(data))
	}
}

func listOver(source *domainfs.Fs) func(string) cm.Result[witfs.ErrorShape, cm.List[witfs.Entry], witfs.Error] {
	return func(path string) cm.Result[witfs.ErrorShape, cm.List[witfs.Entry], witfs.Error] {
		entries, err := source.List(path)
		if err != nil {
			return cm.Err[cm.Result[witfs.ErrorShape, cm.List[witfs.Entry], witfs.Error]](fault.Wire(err))
		}
		listed := make([]witfs.Entry, 0, len(entries))
		for _, entry := range entries {
			listed = append(listed, witEntry(entry))
		}
		return cm.OK[cm.Result[witfs.ErrorShape, cm.List[witfs.Entry], witfs.Error]](cm.ToList(listed))
	}
}

func statOver(source *domainfs.Fs) func(string) cm.Result[witfs.EntryShape, witfs.Entry, witfs.Error] {
	return func(path string) cm.Result[witfs.EntryShape, witfs.Entry, witfs.Error] {
		entry, err := source.Stat(path)
		if err != nil {
			return cm.Err[cm.Result[witfs.EntryShape, witfs.Entry, witfs.Error]](fault.Wire(err))
		}
		return cm.OK[cm.Result[witfs.EntryShape, witfs.Entry, witfs.Error]](witEntry(entry))
	}
}

func removeOver(source *domainfs.Fs) func(string, witfs.Depth) cm.Result[witfs.Error, struct{}, witfs.Error] {
	return func(
		path string,
		depth witfs.Depth,
	) cm.Result[witfs.Error, struct{}, witfs.Error] {
		if err := source.Remove(path, domainfs.Depth(depth)); err != nil {
			return cm.Err[cm.Result[witfs.Error, struct{}, witfs.Error]](fault.Wire(err))
		}
		return cm.OK[cm.Result[witfs.Error, struct{}, witfs.Error]](struct{}{})
	}
}

func witEntry(entry domainfs.Entry) witfs.Entry {
	return witfs.Entry{Name: entry.Name, Dir: entry.Dir, Size: entry.Size, ModifiedMs: entry.ModifiedMs}
}

func NewFiles() (
	files entry.Files,
	source *domainfs.Fs,
	faults *domainfault.Fake,
) {
	faults = domainfault.NewFaults()
	source = domainfs.NewFs(faults, clock.New(time.UnixMilli(ModifiedMs)))
	return fs.New(TableOver(source)), source, faults
}
