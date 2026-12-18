package storm

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/fault/mount"
	"github.com/char2cs/crowbar/api/tests/flows/fault/slowfs"
)

const (
	shimPackage   = "./tests/flows/fake/git"
	shimName      = "git"
	ballastName   = "ballast"
	ballastChunk  = 1 << 20
	ballastMode   = 0o600
	diskFullSize  = 16 << 20
	slowDelay     = 50 * time.Millisecond
	backingSuffix = ".backing"
	backingMode   = 0o700
	ballastLimit  = 2 * diskFullSize / ballastChunk
)

var ErrNeverFull = errors.New("storm: the volume never ran out of space")

func BuildShim(
	ctx context.Context,
	apiDir string,
	outDir string,
) (
	dir string,
	err error,
) {
	build := exec.CommandContext(ctx, "go", "build", "-tags", "noEmbed", "-o", filepath.Join(outDir, shimName), shimPackage)
	build.Dir = apiDir
	if output, runErr := build.CombinedOutput(); runErr != nil {
		return "", fmt.Errorf("build git shim: %w: %s", runErr, output)
	}
	return outDir, nil
}

func MountDiskFull(
	ctx context.Context,
	dir string,
) (
	release func(ctx context.Context) error,
	err error,
) {
	volume := mount.NewTmpfs(dir, diskFullSize, mount.RunMount, mount.RunUnmount)
	if err = volume.Mount(ctx); err != nil {
		return nil, fmt.Errorf("mount disk-full volume: %w", err)
	}
	return volume.Unmount, nil
}

func MountSlow(
	ctx context.Context,
	dir string,
) (
	release func(ctx context.Context) error,
	err error,
) {
	backing := dir + backingSuffix
	if err = os.MkdirAll(backing, backingMode); err != nil {
		return nil, fmt.Errorf("mount slow volume: %w", err)
	}
	mounted, err := slowfs.NewSlowFS(backing, slowfs.Delay(slowDelay)).Mount(ctx, dir)
	if err != nil {
		return nil, fmt.Errorf("mount slow volume: %w", err)
	}
	return func(context.Context) error { return mounted.Unmount() }, nil
}

func FillDisk(
	dir string,
) (
	free func() error,
	err error,
) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, fmt.Errorf("fill disk: %w", err)
	}
	ballast, err := root.OpenFile(ballastName, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, ballastMode)
	if err != nil {
		return nil, errors.Join(fmt.Errorf("fill disk: %w", err), root.Close())
	}
	chunk := make([]byte, ballastChunk)
	free = func() error { return errors.Join(ballast.Close(), root.Remove(ballastName), root.Close()) }
	for range ballastLimit {
		_, err = ballast.Write(chunk)
		if errors.Is(err, syscall.ENOSPC) {
			return free, nil
		}
		if err != nil {
			return nil, errors.Join(fmt.Errorf("fill disk: %w", err), free())
		}
	}
	return nil, errors.Join(fmt.Errorf("fill disk: %s: %w", dir, ErrNeverFull), free())
}
