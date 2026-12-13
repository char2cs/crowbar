package extkit

import (
	"context"
	"encoding/json"
	"fmt"
)

const (
	extCommand       = "ext"
	installCommand   = "install"
	uninstallCommand = "uninstall"
	listCommand      = "list"
	jsonFlag         = "--json"
)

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
