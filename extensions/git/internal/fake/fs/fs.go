package fs

import (
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/clock"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
)

const (
	missingPath  = "no such path "
	notEmptyPath = "directory not empty "
	rootPath     = "/"
)

type Fs struct {
	faults *fault.Faults
	clock  *clock.Clock
	nodes  map[string]fsNode
}

func NewFs(
	faults *fault.Faults,
	clock *clock.Clock,
) *Fs {
	return &Fs{faults: faults, clock: clock, nodes: map[string]fsNode{rootPath: {dir: true}}}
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
	entries []FsEntry,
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
	entry FsEntry,
	err error,
) {
	if err = f.faults.Trip(fault.CallFsStat); err != nil {
		return FsEntry{}, err
	}
	clean := path.Clean(name)
	node, found := f.nodes[clean]
	if !found {
		return FsEntry{}, fault.NewError(fault.KindNotFound, missingPath+name)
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
) FsEntry {
	return FsEntry{
		Name:       path.Base(name),
		Dir:        node.dir,
		Size:       uint64(len(node.data)),
		ModifiedMs: uint64(node.modified.UnixMilli()),
	}
}
