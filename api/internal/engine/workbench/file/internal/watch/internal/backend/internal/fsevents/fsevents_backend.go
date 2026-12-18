//go:build darwin && cgo

package fsevents

/*
#cgo LDFLAGS: -framework CoreServices
#include <stdlib.h>
#include "backend_darwin.h"
*/
import "C"

import (
	"bufio"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/safepath"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/scope"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/stream"
)

const (
	streamLatency   = 0.05
	eventBufferSize = 256
	recordHeaderLen = 8
	recordFlagsLen  = 4
)

const (
	flagCreated  = C.kFSEventStreamEventFlagItemCreated | C.kFSEventStreamEventFlagItemCloned
	flagRemoved  = C.kFSEventStreamEventFlagItemRemoved
	flagRenamed  = C.kFSEventStreamEventFlagItemRenamed
	flagModified = C.kFSEventStreamEventFlagItemModified
	flagMeta     = C.kFSEventStreamEventFlagItemInodeMetaMod | C.kFSEventStreamEventFlagItemXattrMod |
		C.kFSEventStreamEventFlagItemChangeOwner | C.kFSEventStreamEventFlagItemFinderInfoMod
)

var errStreamStart = errors.New("start FSEvents stream")

type fseventsBackend struct {
	spec   stream.Spec
	roots  []streamRoot
	stream C.FSEventStreamRef
	queue  C.dispatch_queue_t
	r, w   *os.File
	out    chan stream.Event
	done   chan struct{}
	exited chan struct{}
	once   sync.Once

	start time.Time

	skipped map[string]bool
	inodes  map[string]inode
}

func New(
	_ context.Context,
	spec stream.Spec,
) (
	be stream.Backend,
	err error,
) {
	r, w, err := os.Pipe()
	if err != nil {
		return nil, fmt.Errorf("event pipe: %w", err)
	}
	b := &fseventsBackend{
		spec:    spec,
		roots:   resolveStreamRoots(spec),
		r:       r,
		w:       w,
		out:     make(chan stream.Event, eventBufferSize),
		done:    make(chan struct{}),
		exited:  make(chan struct{}),
		skipped: make(map[string]bool),
		inodes:  make(map[string]inode),
	}
	cfPaths := C.watchPathsCreate()
	defer C.watchPathsRelease(cfPaths)
	for _, p := range outerRoots(b.roots) {
		cs := C.CString(p)
		C.watchPathsAppend(cfPaths, cs)
		C.free(unsafe.Pointer(cs))
	}
	b.start = time.Now()
	b.queue = C.watchQueueCreate()
	b.stream = C.watchStreamStart(C.int(w.Fd()), C.CFArrayRef(cfPaths), streamLatency, b.queue)
	if b.stream == nil {
		C.watchQueueRelease(b.queue)
		return nil, errors.Join(errStreamStart, r.Close(), w.Close())
	}
	go b.read()
	be = b
	return be, nil
}

func resolveStreamRoots(
	spec stream.Spec,
) (roots []streamRoot) {
	for _, p := range append([]string{spec.Tree}, spec.Anchors...) {
		root, ok := resolveStreamRoot(p, spec.Tree)
		if ok {
			roots = append(roots, root)
		}
	}
	return roots
}

func resolveStreamRoot(
	path string,
	tree string,
) (
	root streamRoot,
	ok bool,
) {
	resolved, err := filepath.EvalSymlinks(path)
	isTree := path == tree
	if err != nil && !isTree {
		return streamRoot{}, false
	}
	if err != nil {
		resolved = safepath.Canonical(path)
	}
	return streamRoot{spelled: path, real: resolved}, true
}

func outerRoots(
	roots []streamRoot,
) (outer []string) {
	for _, r := range roots {
		if isNestedRoot(roots, r) || slices.Contains(outer, r.real) {
			continue
		}
		outer = append(outer, r.real)
	}
	return outer
}

func isNestedRoot(
	roots []streamRoot,
	r streamRoot,
) bool {
	return slices.ContainsFunc(roots, func(o streamRoot) bool {
		return o.real != r.real && scope.Under(r.real, o.real)
	})
}

func (b *fseventsBackend) Events() <-chan stream.Event {
	return b.out
}

func (b *fseventsBackend) Errors() <-chan error {
	return nil
}

func (b *fseventsBackend) Created(
	context.Context,
	string,
) {
}

func (b *fseventsBackend) Removed(string) {}

func (b *fseventsBackend) Close() (err error) {
	b.once.Do(func() {
		close(b.done)
		C.watchStreamStop(b.stream, b.queue)
		C.watchQueueRelease(b.queue)
		wErr := b.w.Close()
		<-b.exited
		err = errors.Join(wErr, b.r.Close())
	})
	return err
}

func (b *fseventsBackend) read() {
	defer close(b.exited)
	defer close(b.out)
	br := bufio.NewReader(b.r)
	var hdr [recordHeaderLen]byte
	for {
		if _, err := io.ReadFull(br, hdr[:]); err != nil {
			return
		}
		path := make([]byte, binary.NativeEndian.Uint32(hdr[recordFlagsLen:]))
		if _, err := io.ReadFull(br, path); err != nil {
			return
		}
		b.deliver(string(path), binary.NativeEndian.Uint32(hdr[:recordFlagsLen]))
	}
}

func (b *fseventsBackend) deliver(
	path string,
	flags uint32,
) {
	name := b.spelled(path)
	if !b.wanted(name) {
		return
	}
	select {
	case b.out <- stream.Event{Name: name, Op: b.opFor(name, flags)}:
	case <-b.done:
	}
}

func (b *fseventsBackend) spelled(
	path string,
) string {
	if len(path) > 1 {
		path = strings.TrimSuffix(path, "/")
	}
	root, found := longestRoot(b.roots, path)
	if !found {
		return path
	}
	return root.spelled + path[len(root.real):]
}

func longestRoot(
	roots []streamRoot,
	path string,
) (
	best streamRoot,
	found bool,
) {
	for _, r := range roots {
		if !scope.Under(path, r.real) {
			continue
		}
		if !found || len(r.real) > len(best.real) {
			best, found = r, true
		}
	}
	return best, found
}

func (b *fseventsBackend) wanted(
	path string,
) bool {
	if b.spec.File || slices.Contains(b.spec.Anchors, path) {
		return true
	}
	if !scope.Under(path, b.spec.Tree) {
		return false
	}
	if path == b.spec.Tree {
		return true
	}
	return !b.hasSkippedAncestor(path)
}

func (b *fseventsBackend) hasSkippedAncestor(
	path string,
) bool {
	dir := b.spec.Tree
	if b.skipDir(dir) {
		return true
	}
	parent := filepath.Dir(path[len(dir)+1:])
	if parent == "." {
		return false
	}
	for _, seg := range strings.Split(parent, string(filepath.Separator)) {
		dir = filepath.Join(dir, seg)
		if b.skipDir(dir) {
			return true
		}
	}
	return false
}

func (b *fseventsBackend) skipDir(
	dir string,
) bool {
	skip, ok := b.skipped[dir]
	if !ok {
		skip = b.spec.Skip(dir)
		b.skipped[dir] = skip
	}
	return skip
}

func (b *fseventsBackend) opFor(
	name string,
	flags uint32,
) (o stream.Op) {
	id, exists := inodeOf(name)
	if !exists {
		delete(b.inodes, name)
		return goneOp(flags)
	}
	prev, seen := b.inodes[name]
	b.inodes[name] = id
	fresh := !seen || prev != id
	if fresh && b.isCreation(flags, id) {
		o |= stream.OpCreate
	}
	if flags&flagModified != 0 {
		o |= stream.OpWrite
	}
	if flags&flagMeta != 0 {
		o |= stream.OpChmod
	}
	if o == 0 {
		o = stream.OpWrite
	}
	return o
}

func (b *fseventsBackend) isCreation(
	flags uint32,
	id inode,
) bool {
	if flags&flagRenamed != 0 {
		return true
	}
	return flags&flagCreated != 0 && !id.born.Before(b.start)
}

func goneOp(
	flags uint32,
) stream.Op {
	if flags&flagRenamed != 0 && flags&flagRemoved == 0 {
		return stream.OpRename
	}
	return stream.OpRemove
}

func inodeOf(
	name string,
) (
	id inode,
	exists bool,
) {
	var st syscall.Stat_t
	if err := syscall.Lstat(name, &st); err != nil {
		return inode{}, false
	}
	return inode{ino: st.Ino, born: time.Unix(st.Birthtimespec.Unix())}, true
}
