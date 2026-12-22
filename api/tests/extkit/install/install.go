package install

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

	"github.com/char2cs/crowbar/api/tests/extkit/cli"
	"github.com/char2cs/crowbar/api/tests/extkit/session"
	"github.com/char2cs/crowbar/api/tests/extkit/subject"
)

const (
	extCommand       = "ext"
	installCommand   = "install"
	uninstallCommand = "uninstall"
	listCommand      = "list"
	jsonFlag         = "--json"
	extensionsPath   = "/v1/extensions"
	BundledID        = "git"
)

var ErrNotApplicable = errors.New("extkit: step would reinstall a bundled subject")

var ErrBundledMismatch = errors.New("extkit: bundled subject differs from its package")

func Install(
	ctx context.Context,
	s *session.Session,
	path string,
) (
	installed Installed,
	err error,
) {
	if err = ext(ctx, s, &installed, installCommand, path, jsonFlag); err != nil {
		return Installed{}, fmt.Errorf("install %s: %w", path, err)
	}
	return installed, nil
}

func Uninstall(
	ctx context.Context,
	s *session.Session,
	id string,
) (
	result Installed,
	err error,
) {
	if err = ext(ctx, s, &result, uninstallCommand, id, jsonFlag); err != nil {
		return Installed{}, fmt.Errorf("uninstall %s: %w", id, err)
	}
	return result, nil
}

func List(
	ctx context.Context,
	s *session.Session,
) (
	held []Installed,
	err error,
) {
	if err = ext(ctx, s, &held, listCommand, jsonFlag); err != nil {
		return nil, fmt.Errorf("list: %w", err)
	}
	return held, nil
}

func ext(
	ctx context.Context,
	s *session.Session,
	out any,
	args ...string,
) error {
	full := append([]string{extCommand}, args...)
	result, err := s.CLI().Run(ctx, full...)
	if err != nil {
		return err
	}
	if result.Code != 0 {
		return &cli.ExitError{Args: full, Code: result.Code, Stderr: result.Stderr}
	}
	if err = json.Unmarshal([]byte(result.Stdout), out); err != nil {
		return fmt.Errorf("decode %q: %w", result.Stdout, err)
	}
	return nil
}

func EnsureInstalled(
	ctx context.Context,
	s *session.Session,
	subj subject.Subject,
) error {
	held, err := List(ctx, s)
	if err != nil {
		return err
	}
	at := slices.IndexFunc(held, func(entry Installed) bool { return entry.ID == subj.ID })
	if at < 0 {
		_, err = Install(ctx, s, subj.Package)
		return err
	}
	if subj.ID != BundledID {
		return nil
	}
	return requireBundled(ctx, s, subj, held[at])
}

func requireBundled(
	ctx context.Context,
	s *session.Session,
	subj subject.Subject,
	held Installed,
) error {
	want, err := packageDigest(subj.Package)
	if err != nil {
		return err
	}
	got, err := installedDigest(ctx, s, subj.ID)
	if err != nil {
		return err
	}
	if held.Version != subj.Version || got != want {
		return fmt.Errorf("bundled %s: installed version %s digest %s, package version %s digest %s: %w", subj.ID, held.Version, got, subj.Version, want, ErrBundledMismatch)
	}
	return nil
}

func installedDigest(
	ctx context.Context,
	s *session.Session,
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
	if err = s.Client().Call(ctx, http.MethodGet, extensionsPath, nil, &listed); err != nil {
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
