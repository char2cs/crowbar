package slow

import (
	"context"
	"syscall"

	"github.com/hanwen/go-fuse/v2/fs"
	"github.com/hanwen/go-fuse/v2/fuse"
)

type delayedNode struct {
	*fs.LoopbackNode
	pause Pause
}

func (n *delayedNode) WrapChild(
	_ context.Context,
	child fs.InodeEmbedder,
) fs.InodeEmbedder {
	loopback, wrappable := child.(*fs.LoopbackNode)
	if !wrappable {
		return child
	}
	return &delayedNode{LoopbackNode: loopback, pause: n.pause}
}

func (n *delayedNode) Lookup(
	ctx context.Context,
	name string,
	out *fuse.EntryOut,
) (
	*fs.Inode,
	syscall.Errno,
) {
	n.pause(ctx)
	return n.LoopbackNode.Lookup(ctx, name, out)
}

func (n *delayedNode) Getattr(
	ctx context.Context,
	handle fs.FileHandle,
	out *fuse.AttrOut,
) syscall.Errno {
	n.pause(ctx)
	return n.LoopbackNode.Getattr(ctx, handle, out)
}

func (n *delayedNode) Open(
	ctx context.Context,
	flags uint32,
) (
	handle fs.FileHandle,
	fuseFlags uint32,
	errno syscall.Errno,
) {
	n.pause(ctx)
	opened, fuseFlags, errno := n.LoopbackNode.Open(ctx, flags)
	loopbackFile, wrappable := opened.(*fs.LoopbackFile)
	if errno != 0 || !wrappable {
		return opened, fuseFlags, errno
	}
	return &delayedFile{LoopbackFile: loopbackFile, pause: n.pause}, fuseFlags | fuse.FOPEN_NOFLUSH, errno
}

func (n *delayedNode) Create(
	ctx context.Context,
	name string,
	flags uint32,
	mode uint32,
	out *fuse.EntryOut,
) (
	node *fs.Inode,
	handle fs.FileHandle,
	fuseFlags uint32,
	errno syscall.Errno,
) {
	n.pause(ctx)
	node, created, fuseFlags, errno := n.LoopbackNode.Create(ctx, name, flags, mode, out)
	loopbackFile, wrappable := created.(*fs.LoopbackFile)
	if errno != 0 || !wrappable {
		return node, created, fuseFlags, errno
	}
	return node, &delayedFile{LoopbackFile: loopbackFile, pause: n.pause}, fuseFlags | fuse.FOPEN_NOFLUSH, errno
}
