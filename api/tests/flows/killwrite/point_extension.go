package killwrite

import (
	"context"
	"fmt"
	"net/http"

	"github.com/char2cs/crowbar/api/tests/extkit"
)

const (
	extensionPathFmt = "/v1/extensions/%s"
	enablePathFmt    = "/v1/extensions/%s/enable"
	disablePathFmt   = "/v1/extensions/%s/disable"
	desiredDisabled  = "disabled"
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

func install(
	config Config,
) Point {
	return Point{
		Name: PointInstall,
		Seed: func(ctx context.Context, w *World) (Scenario, error) {
			return Scenario{}, w.ensureOff(ctx, config.Subject)
		},
		Fire:    func(ctx context.Context, w *World, _ Scenario) error { return w.installPackage(ctx, config.Subject) },
		Applied: atVersion(config.Subject),
		Intact:  anyState,
	}
}

func update(
	config Config,
) Point {
	return Point{
		Name: PointUpdate,
		Seed: func(ctx context.Context, w *World) (Scenario, error) {
			return Scenario{}, w.ensureOn(ctx, config.Subject)
		},
		Fire:    func(ctx context.Context, w *World, _ Scenario) error { return w.installPackage(ctx, config.Update) },
		Applied: atVersion(config.Update),
		Intact:  anyState,
	}
}

func migrate(
	config Config,
) Point {
	return Point{
		Name: PointMigrate,
		Seed: func(ctx context.Context, w *World) (Scenario, error) {
			return Scenario{}, w.ensureOn(ctx, config.Subject)
		},
		Fire:    func(ctx context.Context, w *World, _ Scenario) error { return w.installPackage(ctx, config.Migrate) },
		Applied: atVersion(config.Migrate),
		Intact:  anyState,
	}
}

func disable(
	config Config,
) Point {
	return Point{
		Name: PointDisable,
		Seed: func(ctx context.Context, w *World) (Scenario, error) {
			return Scenario{}, w.ensureOn(ctx, config.Subject)
		},
		Fire: func(ctx context.Context, w *World, _ Scenario) error {
			return w.session.send(ctx, http.MethodPost, fmt.Sprintf(disablePathFmt, config.Subject.ID), nil, nil)
		},
		Applied: func(_ Scenario, snap Snapshot) bool {
			held, found := snap.Extension(config.Subject.ID)
			return found && held.Desired == desiredDisabled
		},
		Intact: anyState,
	}
}

func uninstall(
	config Config,
) Point {
	return Point{
		Name: PointUninstall,
		Seed: func(ctx context.Context, w *World) (Scenario, error) {
			return Scenario{}, w.ensureOn(ctx, config.Subject)
		},
		Fire: func(ctx context.Context, w *World, _ Scenario) error {
			return w.session.send(ctx, http.MethodDelete, fmt.Sprintf(extensionPathFmt, config.Subject.ID), nil, nil)
		},
		Applied: func(_ Scenario, snap Snapshot) bool {
			_, found := snap.Extension(config.Subject.ID)
			return !found
		},
		Intact: anyState,
	}
}
