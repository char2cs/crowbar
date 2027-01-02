package apiproc

import (
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/flow"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/env"
)

const serveExitBound = 5 * time.Second

func ForkApiserve(
	bin env.BinPath,
	argv []string,
	environ []string,
) (
	kill func(),
	stdio protocol.JSONRPCStdio,
	err error,
) {
	if len(argv) == 0 {
		return nil, protocol.JSONRPCStdio{}, errors.New("lifecycle: api transport: empty serve argv")
	}
	executable := bin.Resolve(argv[0])
	cmd := &exec.Cmd{Path: executable, Args: append([]string{executable}, argv[1:]...)}
	cmd.Env = append(cmd.Environ(), environ...)
	ownProcessGroup(cmd)
	stdio, err = protocol.StartServe(cmd)
	if err != nil {
		return nil, protocol.JSONRPCStdio{}, serveFailure(argv[0], err)
	}
	return reapApiserve(cmd).Kill, stdio, nil
}

func serveFailure(
	program string,
	err error,
) error {
	cause := fmt.Errorf("lifecycle: api transport: start %s: %w", program, err)
	if refused, ok := flow.ProgramRefused(filepath.Base(program), program, cause); ok {
		return refused
	}
	return cause
}
