package slowfs

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"

	"github.com/hanwen/go-fuse/v2/fs"
)

const fuseDevice = "/dev/fuse"

var ErrFuseUnavailable = errors.New("fault: FUSE mounting is not available here")

type SlowFS struct {
	backing string
	pause   Pause
}

func NewSlowFS(
	backing string,
	pause Pause,
) SlowFS {
	return SlowFS{backing: backing, pause: pause}
}

func (s SlowFS) Mount(
	ctx context.Context,
	dir string,
) (
	SlowMount,
	error,
) {
	if err := ctx.Err(); err != nil {
		return SlowMount{}, fmt.Errorf("mount slow fs %s: %w", dir, err)
	}
	if _, err := os.Stat(fuseDevice); err != nil {
		return SlowMount{}, fmt.Errorf("mount slow fs %s: %w: %w", dir, ErrFuseUnavailable, err)
	}
	root, err := fs.NewLoopbackRoot(s.backing)
	if err != nil {
		return SlowMount{}, fmt.Errorf("mount slow fs %s: backing %s: %w", dir, s.backing, err)
	}
	loopback, ok := root.(*fs.LoopbackNode)
	if !ok {
		return SlowMount{}, fmt.Errorf("mount slow fs %s: unexpected root %T", dir, root)
	}
	server, err := fs.Mount(dir, &delayedNode{LoopbackNode: loopback, pause: s.pause}, &fs.Options{})
	if err != nil {
		return SlowMount{}, fmt.Errorf("mount slow fs %s: %w", dir, classifyFuse(err))
	}
	return SlowMount{server: server}, nil
}

func classifyFuse(
	err error,
) error {
	if errors.Is(err, os.ErrPermission) || errors.Is(err, exec.ErrNotFound) {
		return errors.Join(ErrFuseUnavailable, err)
	}
	return err
}
