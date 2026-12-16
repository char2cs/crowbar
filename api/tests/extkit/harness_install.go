package extkit

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
)

const (
	extCommand       = "ext"
	installCommand   = "install"
	uninstallCommand = "uninstall"
	listCommand      = "list"
	jsonFlag         = "--json"
	extensionsPath   = "/v1/extensions"
	bundledID        = "git"
)

var ErrNotApplicable = errors.New("extkit: step would reinstall a bundled subject")

var ErrBundledMismatch = errors.New("extkit: bundled subject differs from its package")

func (s *HarnessSession) Install(
	ctx context.Context,
	path string,
) (
	installed HarnessInstalled,
	err error,
) {
	if err = s.ext(ctx, &installed, installCommand, path, jsonFlag); err != nil {
		return HarnessInstalled{}, fmt.Errorf("install %s: %w", path, err)
	}
	return installed, nil
}

func (s *HarnessSession) Uninstall(
	ctx context.Context,
	id string,
) (
	result HarnessInstalled,
	err error,
) {
	if err = s.ext(ctx, &result, uninstallCommand, id, jsonFlag); err != nil {
		return HarnessInstalled{}, fmt.Errorf("uninstall %s: %w", id, err)
	}
	return result, nil
}

func (s *HarnessSession) List(
	ctx context.Context,
) (
	held []HarnessInstalled,
	err error,
) {
	if err = s.ext(ctx, &held, listCommand, jsonFlag); err != nil {
		return nil, fmt.Errorf("list: %w", err)
	}
	return held, nil
}

func (s *HarnessSession) ext(
	ctx context.Context,
	out any,
	args ...string,
) error {
	full := append([]string{extCommand}, args...)
	result, err := s.cli.Run(ctx, full...)
	if err != nil {
		return err
	}
	if result.Code != 0 {
		return &HarnessExitError{Args: full, Code: result.Code, Stderr: result.Stderr}
	}
	if err = json.Unmarshal([]byte(result.Stdout), out); err != nil {
		return fmt.Errorf("decode %q: %w", result.Stdout, err)
	}
	return nil
}

func (s *HarnessSession) ensureInstalled(
	ctx context.Context,
	subject RerunSubject,
) error {
	held, err := s.List(ctx)
	if err != nil {
		return err
	}
	at := slices.IndexFunc(held, func(entry HarnessInstalled) bool { return entry.ID == subject.ID })
	if at < 0 {
		_, err = s.Install(ctx, subject.Package)
		return err
	}
	if subject.ID != bundledID {
		return nil
	}
	return s.requireBundled(ctx, subject, held[at])
}

func (s *HarnessSession) requireBundled(
	ctx context.Context,
	subject RerunSubject,
	held HarnessInstalled,
) error {
	want, err := packageDigest(subject.Package)
	if err != nil {
		return err
	}
	got, err := s.installedDigest(ctx, subject.ID)
	if err != nil {
		return err
	}
	if held.Version != subject.Version || got != want {
		return fmt.Errorf("bundled %s: installed version %s digest %s, package version %s digest %s: %w", subject.ID, held.Version, got, subject.Version, want, ErrBundledMismatch)
	}
	return nil
}

func (s *HarnessSession) installedDigest(
	ctx context.Context,
	id string,
) (
	digest string,
	err error,
) {
	var listed struct {
		Extensions []struct {
			ID     string `json:"id"`
			Digest string `json:"digest"`
		} `json:"extensions"`
	}
	if err = s.client.Call(ctx, http.MethodGet, extensionsPath, nil, &listed); err != nil {
		return "", fmt.Errorf("digest of %s: %w", id, err)
	}
	for _, entry := range listed.Extensions {
		if entry.ID == id {
			return entry.Digest, nil
		}
	}
	return "", fmt.Errorf("digest of %s: %w", id, ErrBundledMismatch)
}

func packageDigest(
	path string,
) (
	digest string,
	err error,
) {
	raw, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return "", fmt.Errorf("digest of package %s: %w", path, err)
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}

func requireReinstallable(
	subject RerunSubject,
) error {
	if subject.ID == bundledID {
		return fmt.Errorf("bundled %s: %w", subject.ID, ErrNotApplicable)
	}
	return nil
}
