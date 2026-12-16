package killwrite

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"

	"github.com/google/uuid"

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
)

func (w *World) installPackage(
	ctx context.Context,
	subject extkit.RerunSubject,
) error {
	body := map[string]string{pathKey: subject.Package}
	return w.session.send(ctx, http.MethodPost, extensionsPath, body, nil)
}

func (w *World) ensureOn(
	ctx context.Context,
	subject extkit.RerunSubject,
) (
	err error,
) {
	snap, err := w.session.snapshot(ctx, "")
	if err != nil {
		return err
	}
	if _, installed := snap.Extension(subject.ID); !installed {
		if err = w.installPackage(ctx, subject); err != nil {
			return fmt.Errorf("ensure on %s: %w", subject.ID, err)
		}
	}
	return w.session.send(ctx, http.MethodPost, fmt.Sprintf(enablePathFmt, subject.ID), nil, nil)
}

func (w *World) ensureOff(
	ctx context.Context,
	subject extkit.RerunSubject,
) (
	err error,
) {
	snap, err := w.session.snapshot(ctx, "")
	if err != nil {
		return err
	}
	if _, installed := snap.Extension(subject.ID); !installed {
		return nil
	}
	return w.session.send(ctx, http.MethodDelete, fmt.Sprintf(extensionPathFmt, subject.ID), nil, nil)
}

func atVersion(
	subject extkit.RerunSubject,
) func(Scenario, Snapshot) bool {
	return func(_ Scenario, snap Snapshot) bool {
		held, found := snap.Extension(subject.ID)
		return found && held.Version == subject.Version
	}
}

func (w *World) ownedThread(
	ctx context.Context,
	subject extkit.RerunSubject,
) (
	Scenario,
	error,
) {
	scenario, err := w.plainSpace(ctx)
	if err != nil {
		return Scenario{}, err
	}
	if err = w.ensureOn(ctx, subject); err != nil {
		return Scenario{}, err
	}
	snap, err := w.settle(ctx, scenario.Space)
	if err != nil {
		return Scenario{}, fmt.Errorf("owned thread: %w", err)
	}
	owned, found := snap.OwnedFolder(subject.ID)
	if !found {
		return Scenario{}, fmt.Errorf("owned thread: %s in %s: %w", subject.ID, scenario.Space, ErrNoOwnedFolder)
	}
	scenario.Source, scenario.Thread = owned.ID, uuid.NewString()
	if err = w.createThread(ctx, scenario.Space, scenario.Thread, owned.ID); err != nil {
		return Scenario{}, err
	}
	return w.remember(ctx, scenario)
}

func seedOwned(
	subject extkit.RerunSubject,
) func(context.Context, *World) (Scenario, error) {
	return func(ctx context.Context, w *World) (Scenario, error) {
		return w.ownedThread(ctx, subject)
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
	return func(scenario Scenario, snap Snapshot) error {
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
		Seed: func(ctx context.Context, w *World) (Scenario, error) {
			if err := w.ensureOff(ctx, config.Subject); err != nil {
				return Scenario{}, err
			}
			return w.remember(ctx, Scenario{})
		},
		Fire:    func(ctx context.Context, w *World, _ Scenario) error { return w.installPackage(ctx, config.Subject) },
		Applied: atVersion(config.Subject),
		Intact: func(_ Scenario, snap Snapshot) error {
			return restsAt(config.Subject.ID, config.Subject.Version)(snap)
		},
	}
}

func update(
	config Config,
) Point {
	return Point{
		Name:    PointUpdate,
		Seed:    seedOwned(config.Subject),
		Fire:    func(ctx context.Context, w *World, _ Scenario) error { return w.installPackage(ctx, config.Update) },
		Applied: atVersion(config.Update),
		Intact: intactAt(func(snap Snapshot) error {
			return errors.Join(present(config.Subject.ID)(snap), restsAt(config.Subject.ID, config.Subject.Version, config.Update.Version)(snap))
		}),
	}
}

func migrate(
	config Config,
) Point {
	return Point{
		Name:    PointMigrate,
		Seed:    seedOwned(config.Subject),
		Fire:    func(ctx context.Context, w *World, _ Scenario) error { return w.installPackage(ctx, config.Migrate) },
		Applied: atVersion(config.Migrate),
		Intact: intactAt(func(snap Snapshot) error {
			return errors.Join(present(config.Subject.ID)(snap), restsAt(config.Subject.ID, config.Subject.Version, config.Migrate.Version)(snap))
		}),
	}
}

func disable(
	config Config,
) Point {
	return Point{
		Name: PointDisable,
		Seed: seedOwned(config.Subject),
		Fire: func(ctx context.Context, w *World, _ Scenario) error {
			return w.session.send(ctx, http.MethodPost, fmt.Sprintf(disablePathFmt, config.Subject.ID), nil, nil)
		},
		Applied: func(_ Scenario, snap Snapshot) bool {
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
		Seed: seedOwned(config.Subject),
		Fire: func(ctx context.Context, w *World, _ Scenario) error {
			return w.session.send(ctx, http.MethodDelete, fmt.Sprintf(extensionPathFmt, config.Subject.ID), nil, nil)
		},
		Applied: func(_ Scenario, snap Snapshot) bool {
			_, found := snap.Extension(config.Subject.ID)
			return !found
		},
		Intact: survives,
	}
}
