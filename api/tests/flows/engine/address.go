package engine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"

	"github.com/char2cs/crowbar/api/tests/flows/engine/health"
	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
)

const pathsCommand = "paths"

var ErrNoSocket = errors.New("develop address: paths reported no socket")

func Develop(
	ctx context.Context,
	binary string,
	home sandbox.Home,
	env map[string]string,
) (
	address string,
	err error,
) {
	cmd := exec.CommandContext(ctx, binary, pathsCommand)
	cmd.Dir = sandbox.LaunchDir
	cmd.Env = home.Env(env)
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
