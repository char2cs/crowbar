package slow

import (
	"context"
	"syscall"

	"github.com/hanwen/go-fuse/v2/fs"
	"github.com/hanwen/go-fuse/v2/fuse"
)

type delayedFile struct {
	*fs.LoopbackFile
	pause Pause
}

func (f *delayedFile) Read(
	ctx context.Context,
	dest []byte,
	offset int64,
) (
	fuse.ReadResult,
	syscall.Errno,
) {
	f.pause(ctx)
	return f.LoopbackFile.Read(ctx, dest, offset)
}

func (f *delayedFile) Write(
	ctx context.Context,
	data []byte,
	offset int64,
) (
	uint32,
	syscall.Errno,
) {
	f.pause(ctx)
	return f.LoopbackFile.Write(ctx, data, offset)
}

func (*delayedFile) PassthroughFd() (
	fd int,
	allowed bool,
) {
	return 0, false
}
