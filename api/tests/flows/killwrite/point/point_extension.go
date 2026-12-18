package point

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/snapshot"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/world"

	"github.com/char2cs/crowbar/api/tests/extkit"
)

const (
	disablePathFmt  = "/v1/extensions/%s/disable"
	desiredDisabled = "disabled"
)

var (
	ErrWrongVersion = errors.New("killwrite: the extension rests at a version no write produced")
	ErrBroughtBack  = errors.New("killwrite: an uninstalled extension still owns a folder")
)

func atVersion(
	subject extkit.RerunSubject,
) func(world.Scenario, snapshot.Snapshot) bool {
	return func(
		_ world.Scenario,
		snap snapshot.Snapshot,
	) bool {
		held, found := snap.Extension(subject.ID)
		return found && held.Version == subject.Version
	}
}

func seedOwned(
	subject extkit.RerunSubject,
) func(context.Context, *world.World) (world.Scenario, error) {
	return func(
		ctx context.Context,
		w *world.World,
	) (
		world.Scenario,
		error,
	) {
		return w.OwnedThread(ctx, subject)
	}
}

func seedDisabled(
	subject extkit.RerunSubject,
) func(context.Context, *world.World) (world.Scenario, error) {
	return func(
		ctx context.Context,
		w *world.World,
	) (
		world.Scenario,
		error,
	) {
		scenario, err := w.OwnedThread(ctx, subject)
		if err != nil {
			return world.Scenario{}, err
		}
		if err = w.Session.Send(ctx, http.MethodPost, fmt.Sprintf(disablePathFmt, subject.ID), nil, nil); err != nil {
			return world.Scenario{}, fmt.Errorf("seed disabled: %w", err)
		}
		return w.Remember(ctx, scenario)
	}
}

func survives(
	scenario world.Scenario,
	snap snapshot.Snapshot,
) error {
	placement, placed := snap.Thread(scenario.Thread)
	_, recorded := snap.Record(scenario.Thread)
	if !placed || !recorded {
		return fmt.Errorf("thread %s placed %t, recorded %t: %w", scenario.Thread, placed, recorded, snapshot.ErrLost)
	}
	folder, found := snap.Folder(placement.Folder)
	if !found {
		return fmt.Errorf("thread %s in folder %s: %w", scenario.Thread, placement.Folder, snapshot.ErrOrphan)
	}
	if folder.State.Kind == snapshot.BusyKind {
		return fmt.Errorf("folder %s: %w", folder.ID, snapshot.ErrBusy)
	}
	return nil
}

func restsAt(
	id string,
	versions ...string,
) func(snapshot.Snapshot) error {
	return func(snap snapshot.Snapshot) error {
		held, found := snap.Extension(id)
		if found && !slices.Contains(versions, held.Version) {
			return fmt.Errorf("extension %s at %q: %w", id, held.Version, ErrWrongVersion)
		}
		return nil
	}
}

func intactAt(
	check func(snapshot.Snapshot) error,
) func(world.Scenario, snapshot.Snapshot) error {
	return func(
		scenario world.Scenario,
		snap snapshot.Snapshot,
	) error {
		return errors.Join(survives(scenario, snap), check(snap))
	}
}

func present(
	id string,
) func(snapshot.Snapshot) error {
	return func(snap snapshot.Snapshot) error {
		if _, found := snap.Extension(id); !found {
			return fmt.Errorf("extension %s: %w", id, snapshot.ErrLost)
		}
		return nil
	}
}

func install(
	config world.Config,
) world.Point {
	return world.Point{
		Name: PointInstall,
		Seed: func(
			ctx context.Context,
			w *world.World,
		) (
			world.Scenario,
			error,
		) {
			if err := w.EnsureOff(ctx, config.Subject); err != nil {
				return world.Scenario{}, err
			}
			return w.Remember(ctx, world.Scenario{})
		},
		Fire: func(
			ctx context.Context,
			w *world.World,
			_ world.Scenario,
		) error {
			return w.InstallPackage(ctx, config.Subject)
		},
		Applied: atVersion(config.Subject),
		Intact: func(
			_ world.Scenario,
			snap snapshot.Snapshot,
		) error {
			return restsAt(config.Subject.ID, config.Subject.Version)(snap)
		},
	}
}

func update(
	config world.Config,
) world.Point {
	return reinstall(PointUpdate, config.Subject, config.Update)
}

func migrate(
	config world.Config,
) world.Point {
	return reinstall(PointMigrate, config.Subject, config.Migrate)
}

func reinstall(
	name string,
	subject extkit.RerunSubject,
	target extkit.RerunSubject,
) world.Point {
	return world.Point{
		Name: name,
		Seed: seedOwned(subject),
		Fire: func(
			ctx context.Context,
			w *world.World,
			_ world.Scenario,
		) error {
			return w.InstallPackage(ctx, target)
		},
		Applied: atVersion(target),
		Intact: intactAt(func(snap snapshot.Snapshot) error {
			return errors.Join(present(subject.ID)(snap), restsAt(subject.ID, subject.Version, target.Version)(snap))
		}),
	}
}

func disable(
	config world.Config,
) world.Point {
	return world.Point{
		Name: PointDisable,
		Seed: seedOwned(config.Subject),
		Fire: func(
			ctx context.Context,
			w *world.World,
			_ world.Scenario,
		) error {
			return w.Session.Send(ctx, http.MethodPost, fmt.Sprintf(disablePathFmt, config.Subject.ID), nil, nil)
		},
		Applied: func(
			_ world.Scenario,
			snap snapshot.Snapshot,
		) bool {
			held, found := snap.Extension(config.Subject.ID)
			return found && held.Desired == desiredDisabled
		},
		Intact: intactAt(present(config.Subject.ID)),
	}
}

func uninstall(
	config world.Config,
) world.Point {
	return world.Point{
		Name: PointUninstall,
		Seed: seedDisabled(config.Subject),
		Fire: func(
			ctx context.Context,
			w *world.World,
			_ world.Scenario,
		) error {
			return w.Session.Send(ctx, http.MethodDelete, fmt.Sprintf(world.ExtensionPathFmt, config.Subject.ID), nil, nil)
		},
		Applied: func(
			_ world.Scenario,
			snap snapshot.Snapshot,
		) bool {
			_, found := snap.Extension(config.Subject.ID)
			return !found
		},
		Intact: func(
			scenario world.Scenario,
			snap snapshot.Snapshot,
		) error {
			return errors.Join(survives(scenario, snap), notBroughtBack(config.Subject.ID, snap))
		},
	}
}

func notBroughtBack(
	id string,
	snap snapshot.Snapshot,
) error {
	if _, installed := snap.Extension(id); installed {
		return nil
	}
	if owned := snap.OwnedFolders(id); owned > 0 {
		return fmt.Errorf("extension %s gone but owns %d folders: %w", id, owned, ErrBroughtBack)
	}
	return nil
}
