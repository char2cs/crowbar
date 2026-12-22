package process

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/budget/internal/limit"
	"github.com/char2cs/crowbar/api/tests/flows/budget/internal/session"
)

const (
	installed          = 20
	cleanDir           = "n"
	loadedDir          = "l"
	copiesDir          = "k"
	extensionsPath     = "/v1/extensions"
	disableGitPath     = "/v1/extensions/git/disable"
	extensionStatusFmt = "/v1/ext/%s/status"
	detailFmt          = "%d extensions, engine %s with them, %s clean with git off"
	unloadDeadline     = 5 * time.Minute
	enabledState       = "enabled"
)

var errNotInstalled = errors.New("budget: not every extension is installed and enabled")

type extensionList struct {
	Extensions []struct {
		ID      string `json:"id"`
		Desired string `json:"desired"`
	} `json:"extensions"`
}

func (p *probe) idle(
	ctx context.Context,
) (
	verdict limit.Verdict,
	err error,
) {
	verdict = limit.Verdict{Row: limit.IdleExtensions()}
	clean, err := p.resident(ctx, cleanDir, unloadGit)
	if err != nil {
		return verdict, fmt.Errorf("idle extensions: clean engine: %w", err)
	}
	copies, err := copyPackages(p.config.Package, filepath.Join(p.root, copiesDir), installed)
	if err != nil {
		return verdict, fmt.Errorf("idle extensions: %w", err)
	}
	loaded, err := p.resident(ctx, loadedDir, install(copies))
	if err != nil {
		return verdict, fmt.Errorf("idle extensions: loaded engine: %w", err)
	}
	row := limit.IdleExtensions()
	detail := fmt.Sprintf(detailFmt, installed, row.Format(loaded), row.Format(clean))
	return limit.Sized(row, loaded-clean, detail), nil
}

func (p *probe) resident(
	ctx context.Context,
	dir string,
	arrange func(context.Context, session.Session) error,
) (
	bytes int64,
	err error,
) {
	spec, _, err := session.NewSpec(ctx, p.config.Binary, p.config.Fakes, filepath.Join(p.root, dir))
	if err != nil {
		return 0, err
	}
	open, err := session.OpenSession(ctx, spec)
	if err != nil {
		return 0, err
	}
	defer func() { err = errors.Join(err, open.Close(ctx)) }()
	if err = arrange(ctx, open); err != nil {
		return 0, err
	}
	if err = awaitUnloaded(ctx, open); err != nil {
		return 0, err
	}
	return residentBytes(open.PID())
}

func unloadGit(
	ctx context.Context,
	open session.Session,
) error {
	_, err := open.Call(ctx, binding.Request{Method: http.MethodPost, Path: disableGitPath})
	return err
}

func install(
	packages []string,
) func(context.Context, session.Session) error {
	return func(
		ctx context.Context,
		open session.Session,
	) error {
		if err := installAll(ctx, open, packages); err != nil {
			return err
		}
		return requireEnabled(ctx, open, len(packages)+1)
	}
}

func installAll(
	ctx context.Context,
	open session.Session,
	packages []string,
) error {
	for _, path := range packages {
		if err := installOne(ctx, open, path); err != nil {
			return fmt.Errorf("install %s: %w", path, err)
		}
	}
	return nil
}

func installOne(
	ctx context.Context,
	open session.Session,
	path string,
) error {
	body, err := json.Marshal(map[string]string{"path": path})
	if err != nil {
		return err
	}
	_, err = open.Call(ctx, binding.Request{Method: http.MethodPost, Path: extensionsPath, Body: body})
	return err
}

func listed(
	ctx context.Context,
	open session.Session,
) (
	list extensionList,
	err error,
) {
	read, err := open.Call(ctx, binding.Request{Method: http.MethodGet, Path: extensionsPath})
	if err != nil {
		return list, err
	}
	return list, read.Data(&list)
}

func requireEnabled(
	ctx context.Context,
	open session.Session,
	want int,
) error {
	list, err := listed(ctx, open)
	if err != nil {
		return err
	}
	enabled := 0
	for _, held := range list.Extensions {
		if held.Desired == enabledState {
			enabled++
		}
	}
	if enabled != want {
		return fmt.Errorf("%d of %d: %w", enabled, want, errNotInstalled)
	}
	return nil
}

func awaitUnloaded(
	ctx context.Context,
	open session.Session,
) error {
	ctx, cancel := context.WithTimeout(ctx, unloadDeadline)
	defer cancel()
	list, err := listed(ctx, open)
	if err != nil {
		return err
	}
	return session.Until(ctx, "every extension to report no live instance", func(
		ctx context.Context,
	) (
		bool,
		error,
	) {
		return unloaded(ctx, open, list)
	})
}

func unloaded(
	ctx context.Context,
	open session.Session,
	list extensionList,
) (
	all bool,
	err error,
) {
	for _, held := range list.Extensions {
		live, liveErr := instances(ctx, open, held.ID)
		if liveErr != nil {
			return false, liveErr
		}
		if live > 0 {
			return false, nil
		}
	}
	return true, nil
}

func instances(
	ctx context.Context,
	open session.Session,
	id string,
) (
	live int,
	err error,
) {
	read, err := open.Call(ctx, binding.Request{Method: http.MethodGet, Path: fmt.Sprintf(extensionStatusFmt, id)})
	if err != nil {
		return 0, err
	}
	var status struct {
		Instances int `json:"instances"`
	}
	return status.Instances, read.Data(&status)
}
