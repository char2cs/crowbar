package migration

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

const (
	markersDir = "upgrades"
	adoptedKey = "adopted-marker"
)

func Adopting(
	number int,
	impl migrate.Impl,
) (
	adoptable migrate.Impl,
) {
	name, ok := legacyNames()[number]
	if !ok {
		return migrate.Impl{}
	}
	adopted := false
	return migrate.Impl{
		Apply: func(
			ctx context.Context,
			env migrate.Env,
			cp *migrate.Checkpoints,
		) (
			counts migrate.Counts,
			err error,
		) {
			adopted, err = adopting(env.Home, name, cp.Done)
			if err != nil {
				return nil, err
			}
			if !adopted {
				return impl.Apply(ctx, env, cp)
			}
			return nil, adopt(env.Home, name, cp)
		},
		Verify: func(
			ctx context.Context,
			env migrate.Env,
		) (
			err error,
		) {
			if adopted || impl.Verify == nil {
				return nil
			}
			return impl.Verify(ctx, env)
		},
	}
}

func adopting(
	h home.Home,
	name string,
	done func(key string) bool,
) (
	adopts bool,
	err error,
) {
	present, err := markerPresent(h, name)
	if err != nil {
		return false, err
	}
	return present || done(adoptedKey), nil
}

func adopt(
	h home.Home,
	name string,
	cp *migrate.Checkpoints,
) (
	err error,
) {
	if !cp.Done(adoptedKey) {
		if err := cp.Mark(adoptedKey, migrate.Counts{"adopted": 1}); err != nil {
			return err
		}
	}
	return removeMarker(h, name)
}

func markerSubject(
	name string,
) (
	subject string,
) {
	return path.Join("state", markersDir, name)
}

func markerPresent(
	h home.Home,
	name string,
) (
	present bool,
	err error,
) {
	_, err = os.Lstat(filepath.Join(h.State(), markersDir, name))
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("migration: marker %s: %w", name, err)
	}
	return true, nil
}

func removeMarker(
	h home.Home,
	name string,
) (
	err error,
) {
	dir := filepath.Join(h.State(), markersDir)
	if err := os.Remove(filepath.Join(dir, name)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("migration: delete marker %s: %w", name, err)
	}
	return removeEmptyMarkersDir(dir)
}

func removeEmptyMarkersDir(
	dir string,
) (
	err error,
) {
	left, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err == nil && len(left) > 0 {
		return nil
	}
	if err != nil {
		return fmt.Errorf("migration: read %s: %w", dir, err)
	}
	if err := os.Remove(dir); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("migration: delete %s: %w", dir, err)
	}
	return nil
}
