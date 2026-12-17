package killwrite

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"

	"github.com/char2cs/crowbar/api/tests/extkit"
)

const (
	extensionPathFmt = "/v1/extensions/%s"
	enablePathFmt    = "/v1/extensions/%s/enable"
	disablePathFmt   = "/v1/extensions/%s/disable"
	desiredDisabled  = "disabled"
)

var (
	ErrNoOwnedFolder = errors.New("killwrite: the extension owns no folder in the space")
	ErrWrongVersion  = errors.New("killwrite: the extension rests at a version no write produced")
	ErrBroughtBack   = errors.New("killwrite: an uninstalled extension still owns a folder")
)

func atVersion(
	subject extkit.RerunSubject,
) func(Scenario, Snapshot) bool {
	return func(
		_ Scenario,
		snap Snapshot,
	) bool {
		held, found := snap.Extension(subject.ID)
		return found && held.Version == subject.Version
	}
}

func seedOwned(
	subject extkit.RerunSubject,
) func(context.Context, *World) (Scenario, error) {
	return func(
		ctx context.Context,
		w *World,
	) (
		Scenario,
		error,
	) {
		return w.ownedThread(ctx, subject)
	}
}

func seedDisabled(
	subject extkit.RerunSubject,
) func(context.Context, *World) (Scenario, error) {
	return func(
		ctx context.Context,
		w *World,
	) (
		Scenario,
		error,
	) {
		scenario, err := w.ownedThread(ctx, subject)
		if err != nil {
			return Scenario{}, err
		}
		if err = w.session.send(ctx, http.MethodPost, fmt.Sprintf(disablePathFmt, subject.ID), nil, nil); err != nil {
			return Scenario{}, fmt.Errorf("seed disabled: %w", err)
		}
		return w.remember(ctx, scenario)
	}
}

func survives(
	scenario Scenario,
	snap Snapshot,
) error {
	placement, placed := snap.Thread(scenario.Thread)
	_, recorded := snap.Record(scenario.Thread)
	if !placed || !recorded {
		return fmt.Errorf("thread %s placed %t, recorded %t: %w", scenario.Thread, placed, recorded, ErrLost)
	}
	folder, found := snap.Folder(placement.Folder)
	if !found {
		return fmt.Errorf("thread %s in folder %s: %w", scenario.Thread, placement.Folder, ErrOrphan)
	}
	if folder.State.Kind == busyKind {
		return fmt.Errorf("folder %s: %w", folder.ID, ErrBusy)
	}
	return nil
}

func restsAt(
	id string,
	versions ...string,
) func(Snapshot) error {
	return func(snap Snapshot) error {
		held, found := snap.Extension(id)
		if found && !slices.Contains(versions, held.Version) {
			return fmt.Errorf("extension %s at %q: %w", id, held.Version, ErrWrongVersion)
		}
		return nil
	}
}

func intactAt(
	check func(Snapshot) error,
) func(Scenario, Snapshot) error {
	return func(
		scenario Scenario,
		snap Snapshot,
	) error {
		return errors.Join(survives(scenario, snap), check(snap))
	}
}

func present(
	id string,
) func(Snapshot) error {
	return func(snap Snapshot) error {
		if _, found := snap.Extension(id); !found {
			return fmt.Errorf("extension %s: %w", id, ErrLost)
		}
		return nil
	}
}

func install(
	config Config,
) Point {
	return Point{
		Name: PointInstall,
		Seed: func(
			ctx context.Context,
			w *World,
		) (
			Scenario,
			error,
		) {
			if err := w.ensureOff(ctx, config.Subject); err != nil {
				return Scenario{}, err
			}
			return w.remember(ctx, Scenario{})
		},
		Fire: func(
			ctx context.Context,
			w *World,
			_ Scenario,
		) error {
			return w.installPackage(ctx, config.Subject)
		},
		Applied: atVersion(config.Subject),
		Intact: func(
			_ Scenario,
			snap Snapshot,
		) error {
			return restsAt(config.Subject.ID, config.Subject.Version)(snap)
		},
	}
}

func update(
	config Config,
) Point {
	return reinstall(PointUpdate, config.Subject, config.Update)
}

func migrate(
	config Config,
) Point {
	return reinstall(PointMigrate, config.Subject, config.Migrate)
}

func reinstall(
	name string,
	subject extkit.RerunSubject,
	target extkit.RerunSubject,
) Point {
	return Point{
		Name: name,
		Seed: seedOwned(subject),
		Fire: func(
			ctx context.Context,
			w *World,
			_ Scenario,
		) error {
			return w.installPackage(ctx, target)
		},
		Applied: atVersion(target),
		Intact: intactAt(func(snap Snapshot) error {
			return errors.Join(present(subject.ID)(snap), restsAt(subject.ID, subject.Version, target.Version)(snap))
		}),
	}
}

func disable(
	config Config,
) Point {
	return Point{
		Name: PointDisable,
		Seed: seedOwned(config.Subject),
		Fire: func(
			ctx context.Context,
			w *World,
			_ Scenario,
		) error {
			return w.session.send(ctx, http.MethodPost, fmt.Sprintf(disablePathFmt, config.Subject.ID), nil, nil)
		},
		Applied: func(
			_ Scenario,
			snap Snapshot,
		) bool {
			held, found := snap.Extension(config.Subject.ID)
			return found && held.Desired == desiredDisabled
		},
		Intact: intactAt(present(config.Subject.ID)),
	}
}

func uninstall(
	config Config,
) Point {
	return Point{
		Name: PointUninstall,
		Seed: seedDisabled(config.Subject),
		Fire: func(
			ctx context.Context,
			w *World,
			_ Scenario,
		) error {
			return w.session.send(ctx, http.MethodDelete, fmt.Sprintf(extensionPathFmt, config.Subject.ID), nil, nil)
		},
		Applied: func(
			_ Scenario,
			snap Snapshot,
		) bool {
			_, found := snap.Extension(config.Subject.ID)
			return !found
		},
		Intact: func(
			scenario Scenario,
			snap Snapshot,
		) error {
			return errors.Join(survives(scenario, snap), notBroughtBack(config.Subject.ID, snap))
		},
	}
}

func notBroughtBack(
	id string,
	snap Snapshot,
) error {
	if _, installed := snap.Extension(id); installed {
		return nil
	}
	if owned := snap.OwnedFolders(id); owned > 0 {
		return fmt.Errorf("extension %s gone but owns %d folders: %w", id, owned, ErrBroughtBack)
	}
	return nil
}
