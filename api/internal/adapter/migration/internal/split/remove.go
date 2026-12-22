package split

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/place"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/retire"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	migratestep "github.com/char2cs/crowbar/api/internal/core/migrate/step"
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

func presentSources(
	h home.Home,
) (
	present []string,
	err error,
) {
	return presentIn(h, place.Sources())
}

func presentIn(
	h home.Home,
	rels []string,
) (
	present []string,
	err error,
) {
	for _, rel := range rels {
		_, err := os.Stat(place.Source(h, rel))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %s: %w", splitScope, rel, err)
		}
		present = append(present, rel)
	}
	return present, nil
}

func RemoveSources(
	ctx context.Context,
	env migratestep.Env,
	rels []string,
) (
	counts tally.Counts,
	err error,
) {
	present, err := presentIn(env.Home, rels)
	if err != nil || len(present) == 0 {
		return nil, err
	}
	held, err := heldInBackup(env, present)
	if err != nil {
		return nil, err
	}
	counts = tally.Counts{}
	for _, rel := range present {
		if !held[rel] {
			env.Log.WarnContext(ctx, splitScope+": kept a source the backup does not hold", "file", rel)
			counts["kept_files"]++
			continue
		}
		if err := removeSource(env.Home, rel); err != nil {
			return nil, err
		}
		counts["deleted_files"]++
	}
	return counts, nil
}

func heldInBackup(
	env migratestep.Env,
	rels []string,
) (
	held map[string]bool,
	err error,
) {
	backup, err := env.History.Backup()
	if err != nil || backup == "" {
		return map[string]bool{}, err
	}
	same, err := migrate.SameInBackup(backup, env.Home.Root(), rels)
	if err != nil {
		return nil, err
	}
	held = map[string]bool{}
	for rel := range same {
		held[rel] = true
	}
	return held, nil
}

func removeSource(
	h home.Home,
	rel string,
) (
	err error,
) {
	path := place.Source(h, rel)
	for _, suffix := range []string{"", retire.WalSuffix, retire.ShmSuffix} {
		if err := os.Remove(path + suffix); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("%s: remove %s: %w", splitScope, rel+suffix, err)
		}
	}
	return nil
}
