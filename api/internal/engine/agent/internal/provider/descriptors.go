package provider

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

const (
	severityError = "error"
	idLetters     = "abcdefghijklmnopqrstuvwxyz"
	idDigits      = "0123456789"
	idSeparators  = "_-"
	dirMode       = 0o700
	fileMode      = 0o600
)

type Descriptors struct {
	registry *descriptor.Registry
}

func NewDescriptors(
	registry *descriptor.Registry,
) *Descriptors {
	return &Descriptors{registry: registry}
}

func (d *Descriptors) Reports(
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

func (d *Descriptors) Blocked(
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
		if report.OK() || report.FellBack {
			continue
		}
		blocked[report.ID] = firstError(report)
	}
	return blocked, nil
}

func (d *Descriptors) Install(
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

func (d *Descriptors) accept(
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
	if !validID(report.ID) {
		return "", fmt.Errorf("agent: descriptor id must start with a lowercase letter and contain only lowercase letters, digits, underscores or hyphens: %w", problem.ErrUnprocessable)
	}
	return report.ID, nil
}

func (d *Descriptors) requireNew(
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

func firstError(
	report descriptor.Report,
) error {
	for _, finding := range report.Findings {
		if string(finding.Severity) == severityError {
			return fmt.Errorf("%w: %s (line %d): %s", ErrBlocked, report.ID, finding.Line, finding.Message)
		}
	}
	return fmt.Errorf("%w: %s", ErrBlocked, report.ID)
}

func validID(id string) bool {
	if id == "" || !strings.ContainsRune(idLetters, rune(id[0])) {
		return false
	}
	return !strings.ContainsFunc(id, notIDRune)
}

func notIDRune(r rune) bool {
	return !strings.ContainsRune(idLetters+idDigits+idSeparators, r)
}
