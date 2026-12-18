package engine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"

	"github.com/char2cs/crowbar/api/tests/flows/engine/health"
)

const pathsCommand = "paths"

var ErrNoSocket = errors.New("develop address: paths reported no socket")

func developAddress(
	ctx context.Context,
	spec Spec,
) (
	address string,
	err error,
) {
	cmd := exec.CommandContext(ctx, spec.Binary.Path, pathsCommand)
	cmd.Dir = spec.Home.Root
	cmd.Env = spec.Home.Env(spec.Env)
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("develop address: %w", err)
	}
	var report struct {
		Socket string `json:"socket"`
	}
	if err = json.Unmarshal(output, &report); err != nil {
		return "", fmt.Errorf("develop address: decode: %w", err)
	}
	if report.Socket == "" {
		return "", ErrNoSocket
	}
	return health.UnixScheme + report.Socket, nil
}
