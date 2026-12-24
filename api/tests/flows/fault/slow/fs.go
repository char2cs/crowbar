package slow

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

type FS struct {
	backing string
	pause   Pause
}

func NewFS(
	backing string,
	pause Pause,
) FS {
	return FS{backing: backing, pause: pause}
}

func (s FS) Mount(
	ctx context.Context,
	dir string,
) (
	Mount,
	error,
) {
	if err := ctx.Err(); err != nil {
		return Mount{}, fmt.Errorf("mount slow fs %s: %w", dir, err)
	}
	if err := openFuse(); err != nil {
		return Mount{}, fmt.Errorf("mount slow fs %s: %w: %w", dir, ErrFuseUnavailable, err)
	}
	root, err := fs.NewLoopbackRoot(s.backing)
	if err != nil {
		return Mount{}, fmt.Errorf("mount slow fs %s: backing %s: %w", dir, s.backing, err)
	}
	loopback, ok := root.(*fs.LoopbackNode)
	if !ok {
		return Mount{}, fmt.Errorf("mount slow fs %s: unexpected root %T", dir, root)
	}
	server, err := fs.Mount(dir, &delayedNode{LoopbackNode: loopback, pause: s.pause}, &fs.Options{})
	if err != nil {
		return Mount{}, fmt.Errorf("mount slow fs %s: %w", dir, classifyFuse(err))
	}
	return Mount{server: server}, nil
}

func openFuse() error {
	device, err := os.OpenFile(fuseDevice, os.O_RDWR, 0)
	if err != nil {
		return err
	}
	return device.Close()
}

func classifyFuse(
	err error,
) error {
	if errors.Is(err, os.ErrPermission) || errors.Is(err, exec.ErrNotFound) {
		return errors.Join(ErrFuseUnavailable, err)
	}
	return err
}
