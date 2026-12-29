package registry

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

const (
	severityError = "error"
	dirMode       = 0o700
	fileMode      = 0o600
	parkedSuffix  = ".removed"
)

type registered struct {
	registry descriptor.Registry
}

func NewDescriptors(
	registry descriptor.Registry,
) Descriptors {
	return &registered{registry: registry}
}

func (d *registered) Reports(
	_ context.Context,
) (
	reports []descriptor.Report,
	err error,
) {
	reports, err = d.registry.ValidateAll()
	if err != nil {
		return nil, fmt.Errorf("agent: descriptor reports: %w", err)
	}
	return reports, nil
}

func (d *registered) Blocked(
	_ context.Context,
) (
	blocked map[string]error,
	err error,
) {
	reports, err := d.registry.ValidateAll()
	if err != nil {
		return nil, fmt.Errorf("agent: descriptor gate: %w", err)
	}
	blocked = map[string]error{}
	for _, report := range reports {
		if err := blockReason(report); err != nil {
			blocked[report.ID] = err
		}
	}
	return blocked, nil
}

func (d *registered) Install(
	_ context.Context,
	raw []byte,
) (
	id string,
	err error,
) {
	id, err = d.accept(raw)
	if err != nil {
		return "", err
	}
	path := d.registry.OverridePath(id)
	if path == "" {
		return "", fmt.Errorf("agent: descriptor home is empty: %w", problem.ErrUnprocessable)
	}
	if err := d.requireNew(id); err != nil {
		return "", err
	}
	if err := write(filepath.Clean(path), id, raw); err != nil {
		return "", err
	}
	return id, nil
}

func (d *registered) Require(
	_ context.Context,
	id string,
) error {
	reports, err := d.registry.ValidateAll()
	if err != nil {
		return fmt.Errorf("agent: descriptor gate: %w", err)
	}
	for _, report := range reports {
		if report.ID == id {
			return blockReason(report)
		}
	}
	return fmt.Errorf("agent: descriptor gate: %q: %w", id, descriptor.ErrUnknown)
}

func (d *registered) Remove(
	ctx context.Context,
	id string,
	inUse func(ctx context.Context, id string) (bool, error),
	forget func(ctx context.Context, id string) error,
) error {
	if err := d.requireCustom(id); err != nil {
		return fmt.Errorf("agent: remove descriptor %q: %w", id, err)
	}
	if err := requireUnused(ctx, id, inUse); err != nil {
		return fmt.Errorf("agent: remove descriptor %q: %w", id, err)
	}
	err := remove(filepath.Clean(d.registry.OverridePath(id)), func() error {
		if err := requireUnused(ctx, id, inUse); err != nil {
			return err
		}
		return forget(ctx, id)
	})
	if err != nil {
		return fmt.Errorf("agent: remove descriptor %q: %w", id, err)
	}
	return nil
}

func (d *registered) requireCustom(
	id string,
) error {
	if err := requireInstallable(id); err != nil {
		return err
	}
	if _, shipped := d.registry.EmbeddedSource(id); shipped {
		return ErrShipped
	}
	if !d.registry.Custom(id) {
		return ErrMissing
	}
	return nil
}

func requireUnused(
	ctx context.Context,
	id string,
	inUse func(ctx context.Context, id string) (bool, error),
) error {
	used, err := inUse(ctx, id)
	if err != nil {
		return fmt.Errorf("wait for its chats to stop: %w", err)
	}
	if used {
		return ErrInUse
	}
	return nil
}

func (d *registered) accept(
	raw []byte,
) (
	id string,
	err error,
) {
	report := d.registry.Report(raw)
	for _, finding := range report.Findings {
		if string(finding.Severity) == severityError {
			return "", fmt.Errorf("agent: descriptor line %d: %s: %w", finding.Line, finding.Message, problem.ErrUnprocessable)
		}
	}
	if err := requireInstallable(report.ID); err != nil {
		return "", err
	}
	return report.ID, nil
}

func requireInstallable(
	id string,
) error {
	if descriptor.InstallableID(id) {
		return nil
	}
	return fmt.Errorf("agent: descriptor id must start with a lowercase letter and contain only lowercase letters, digits, underscores or hyphens: %w", problem.ErrUnprocessable)
}

func (d *registered) requireNew(
	id string,
) error {
	sources, err := d.registry.Sources()
	if err != nil {
		return fmt.Errorf("agent: list descriptors: %w", err)
	}
	if slices.ContainsFunc(sources, func(source descriptor.Source) bool { return source.ID == id }) {
		return fmt.Errorf("%w: %q", ErrExists, id)
	}
	return nil
}

func remove(
	path string,
	settle func() error,
) (
	err error,
) {
	root, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return fmt.Errorf("open descriptor directory: %w", err)
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	name := filepath.Base(path)
	parked := name + parkedSuffix
	err = root.Rename(name, parked)
	if errors.Is(err, fs.ErrNotExist) {
		return ErrMissing
	}
	if err != nil {
		return err
	}
	if err = settle(); err != nil {
		return errors.Join(err, root.Rename(parked, name))
	}
	return root.Remove(parked)
}

func write(
	path string,
	id string,
	raw []byte,
) (
	err error,
) {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, dirMode); err != nil {
		return fmt.Errorf("agent: create descriptor directory: %w", err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return fmt.Errorf("agent: open descriptor directory: %w", err)
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	name := filepath.Base(path)
	file, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, fileMode)
	if errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("%w: %q", ErrExists, id)
	}
	if err != nil {
		return fmt.Errorf("agent: create descriptor: %w", err)
	}
	if _, err = file.Write(raw); err != nil {
		return errors.Join(fmt.Errorf("agent: write descriptor: %w", err), file.Close(), root.Remove(name))
	}
	if err = file.Close(); err != nil {
		return errors.Join(fmt.Errorf("agent: close descriptor: %w", err), root.Remove(name))
	}
	return nil
}

func blockReason(
	report descriptor.Report,
) error {
	if report.OK() || report.FellBack {
		return nil
	}
	for _, finding := range report.Findings {
		if string(finding.Severity) == severityError {
			return fmt.Errorf("%w: %s (line %d): %s", ErrBlocked, report.ID, finding.Line, finding.Message)
		}
	}
	return fmt.Errorf("%w: %s", ErrBlocked, report.ID)
}
