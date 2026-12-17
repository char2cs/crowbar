package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
)

const pathsCommand = "paths"

type pathsReport struct {
	Socket string `json:"socket"`
}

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
	var report pathsReport
	if err = json.Unmarshal(output, &report); err != nil {
		return "", fmt.Errorf("develop address: decode: %w", err)
	}
	return unixScheme + report.Socket, nil
}
