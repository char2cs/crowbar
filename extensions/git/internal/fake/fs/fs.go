package fs

import (
	"errors"
	"maps"
	"path"
	"slices"
	"strings"

	"go.bytecodealliance.org/cm"

	witfs "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/fs"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/clock"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	hostfs "github.com/char2cs/crowbar/extensions/git/internal/host/fs"
)

const (
	missingPath  = "no such path "
	notEmptyPath = "directory not empty "
	rootPath     = "/"
)

type Fs struct {
	faults *fault.Fake
	clock  *clock.Clock
	nodes  map[string]fsNode
}

func NewFs(
	faults *fault.Fake,
	timeSource *clock.Clock,
) *Fs {
	return &Fs{faults: faults, clock: timeSource, nodes: map[string]fsNode{rootPath: {dir: true}}}
}

func (f *Fs) Read(
	name string,
	offset uint64,
	length uint32,
) (
	data []byte,
	err error,
) {
	if err = f.faults.Trip(fault.CallFsRead); err != nil {
		return nil, err
	}
	node, found := f.nodes[path.Clean(name)]
	if !found || node.dir {
		return nil, fault.NewError(fault.KindNotFound, missingPath+name)
	}
	start := min(offset, uint64(len(node.data)))
	end := min(start+uint64(length), uint64(len(node.data)))
	return slices.Clone(node.data[start:end]), nil
}

func (f *Fs) Write(
	name string,
	data []byte,
) error {
	if err := f.faults.Trip(fault.CallFsWrite); err != nil {
		return err
	}
	clean := path.Clean(name)
	f.makeDirs(path.Dir(clean))
	f.nodes[clean] = fsNode{data: slices.Clone(data), modified: f.clock.Now()}
	return nil
}

func (f *Fs) List(name string) (
	entries []Entry,
	err error,
) {
	if err = f.faults.Trip(fault.CallFsList); err != nil {
		return nil, err
	}
	clean := path.Clean(name)
	if node, found := f.nodes[clean]; !found || !node.dir {
		return nil, fault.NewError(fault.KindNotFound, missingPath+name)
	}
	for _, child := range slices.Sorted(maps.Keys(f.nodes)) {
		if child != clean && path.Dir(child) == clean {
			entries = append(entries, entryOf(child, f.nodes[child]))
		}
	}
	return entries, nil
}

func (f *Fs) Stat(name string) (
	entry Entry,
	err error,
) {
	if err = f.faults.Trip(fault.CallFsStat); err != nil {
		return Entry{}, err
	}
	clean := path.Clean(name)
	node, found := f.nodes[clean]
	if !found {
		return Entry{}, fault.NewError(fault.KindNotFound, missingPath+name)
	}
	return entryOf(clean, node), nil
}

func (f *Fs) Remove(
	name string,
	depth Depth,
) error {
	if err := f.faults.Trip(fault.CallFsRemove); err != nil {
		return err
	}
	clean := path.Clean(name)
	if _, found := f.nodes[clean]; !found {
		return fault.NewError(fault.KindNotFound, missingPath+name)
	}
	below := f.below(clean)
	if depth == DepthSingle && len(below) > 0 {
		return fault.NewError(fault.KindFailed, notEmptyPath+name)
	}
	for _, child := range below {
		delete(f.nodes, child)
	}
	delete(f.nodes, clean)
	return nil
}

func (f *Fs) Rename(
	from string,
	to string,
) error {
	if err := f.faults.Trip(fault.CallFsRename); err != nil {
		return err
	}
	source := path.Clean(from)
	node, found := f.nodes[source]
	if !found {
		return fault.NewError(fault.KindNotFound, missingPath+from)
	}
	target := path.Clean(to)
	f.makeDirs(path.Dir(target))
	for _, child := range f.below(source) {
		f.nodes[target+strings.TrimPrefix(child, source)] = f.nodes[child]
		delete(f.nodes, child)
	}
	f.nodes[target] = node
	delete(f.nodes, source)
	return nil
}

func (f *Fs) Mkdir(name string) error {
	if err := f.faults.Trip(fault.CallFsMkdir); err != nil {
		return err
	}
	f.makeDirs(path.Clean(name))
	return nil
}

func (f *Fs) makeDirs(dir string) {
	for current := dir; current != rootPath && current != "."; current = path.Dir(current) {
		if _, found := f.nodes[current]; !found {
			f.nodes[current] = fsNode{dir: true, modified: f.clock.Now()}
		}
	}
}

func (f *Fs) below(dir string) []string {
	prefix := strings.TrimSuffix(dir, rootPath) + rootPath
	return slices.DeleteFunc(slices.Sorted(maps.Keys(f.nodes)), func(candidate string) bool {
		return !strings.HasPrefix(candidate, prefix)
	})
}

func entryOf(
	name string,
	node fsNode,
) Entry {
	return Entry{
		Name:       path.Base(name),
		Dir:        node.dir,
		Size:       uint64(len(node.data)),
		ModifiedMs: uint64(node.modified.UnixMilli()),
	}
}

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
		location string,
		offset uint64,
		length uint32,
	) cm.Result[witfs.ErrorShape, cm.List[uint8], witfs.Error] {
		data, err := source.Read(location, offset, length)
		if err != nil {
			return cm.Err[cm.Result[witfs.ErrorShape, cm.List[uint8], witfs.Error]](tfsWitError(err))
		}
		return cm.OK[cm.Result[witfs.ErrorShape, cm.List[uint8], witfs.Error]](cm.ToList(data))
	}
}

func tfsListOver(source *Fs) func(string) cm.Result[witfs.ErrorShape, cm.List[witfs.Entry], witfs.Error] {
	return func(location string) cm.Result[witfs.ErrorShape, cm.List[witfs.Entry], witfs.Error] {
		entries, err := source.List(location)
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
	return func(location string) cm.Result[witfs.EntryShape, witfs.Entry, witfs.Error] {
		entry, err := source.Stat(location)
		if err != nil {
			return cm.Err[cm.Result[witfs.EntryShape, witfs.Entry, witfs.Error]](tfsWitError(err))
		}
		return cm.OK[cm.Result[witfs.EntryShape, witfs.Entry, witfs.Error]](tfsWitEntry(entry))
	}
}

func tfsRemoveOver(source *Fs) func(string, witfs.Depth) cm.Result[witfs.Error, struct{}, witfs.Error] {
	return func(
		location string,
		depth witfs.Depth,
	) cm.Result[witfs.Error, struct{}, witfs.Error] {
		if err := source.Remove(location, Depth(depth)); err != nil {
			return cm.Err[cm.Result[witfs.Error, struct{}, witfs.Error]](tfsWitError(err))
		}
		return cm.OK[cm.Result[witfs.Error, struct{}, witfs.Error]](struct{}{})
	}
}

func tfsWitEntry(entry Entry) witfs.Entry {
	return witfs.Entry{Name: entry.Name, Dir: entry.Dir, Size: entry.Size, ModifiedMs: entry.ModifiedMs}
}

func tfsWitError(err error) types.Error {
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
