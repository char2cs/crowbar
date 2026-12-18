package serve

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"

	"github.com/char2cs/crowbar/api/tests/flows/fake/hermes/cmd/internal/environment"
	"github.com/char2cs/crowbar/api/tests/flows/fake/hermes/cmd/internal/gateway"
)

const (
	stateFileName = ".hermes-fake-gateway"
	envHome       = "HOME"
	envOwner      = "HERMES_FAKE_GATEWAY_OWNER"
	stateMode     = 0o600
	lineEnd       = '\n'
)

func attach(
	ctx context.Context,
	env environment.Environment,
) int {
	line, err := live(ctx, env)
	if err != nil {
		line, err = launch(env)
	}
	if err != nil {
		return exitFailure
	}
	if _, err = env.Stdout.Write(line); err != nil {
		return exitFailure
	}
	return exitClean
}

func live(
	ctx context.Context,
	env environment.Environment,
) (
	line []byte,
	err error,
) {
	data, err := os.ReadFile(statePath(env))
	if err != nil {
		return nil, fmt.Errorf("read state: %w", err)
	}
	var state gateway.GatewayState
	if err = json.Unmarshal(data, &state); err != nil {
		return nil, fmt.Errorf("decode state: %w", err)
	}
	var recorded gateway.Announcement
	if err = json.Unmarshal([]byte(state.Line), &recorded); err != nil {
		return nil, fmt.Errorf("decode announcement: %w", err)
	}
	target, err := url.Parse(recorded.URL)
	if err != nil {
		return nil, fmt.Errorf("parse state: %w", err)
	}
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", target.Host)
	if err != nil {
		return nil, fmt.Errorf("dial recorded gateway: %w", err)
	}
	return []byte(state.Line), conn.Close()
}

func launch(
	env environment.Environment,
) (
	line []byte,
	err error,
) {
	child := &exec.Cmd{
		Path: env.Executable,
		Args: []string{env.Executable, verbGateway, verbRun},
		Env:  append(os.Environ(), envOwner+"="+strconv.Itoa(env.Parent)),
	}
	out, err := child.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("gateway output: %w", err)
	}
	if err = child.Start(); err != nil {
		return nil, fmt.Errorf("start gateway: %w", err)
	}
	if line, err = bufio.NewReader(out).ReadBytes(lineEnd); err != nil {
		return nil, errors.Join(fmt.Errorf("read announcement: %w", err), child.Process.Kill(), child.Wait())
	}
	if err = record(env, gateway.GatewayState{Line: string(line), PID: child.Process.Pid}); err != nil {
		return nil, errors.Join(err, child.Process.Kill(), child.Wait())
	}
	return line, child.Process.Release()
}

func record(
	env environment.Environment,
	state gateway.GatewayState,
) error {
	data, err := json.Marshal(state)
	if err != nil {
		return fmt.Errorf("encode state: %w", err)
	}
	if err = os.WriteFile(statePath(env), data, stateMode); err != nil {
		return fmt.Errorf("record gateway: %w", err)
	}
	return nil
}

func statePath(
	env environment.Environment,
) string {
	home, _ := env.Lookup(envHome)
	return filepath.Join(home, stateFileName)
}
