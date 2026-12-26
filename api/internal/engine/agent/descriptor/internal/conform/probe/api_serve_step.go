package probe

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/channel"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/process"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/step"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/api"
)

const (
	stepAPIServe = "api_serve"
	serveDirName = "serve"
)

func ServeAPI(
	ctx context.Context,
	l Host,
) step.Outcome {
	if !channel.IsAPITransport(l.Descriptor()) {
		return step.Skip(stepAPIServe, "not an api-transport provider")
	}
	if l.Runtime().Argv.APIDialed() {
		return dialAPI(ctx, l)
	}
	argv, declared := l.Runtime().Argv.APIServeArgv(l.TemplateCtx(filepath.Join(l.Scratch(), serveDirName)))
	if !declared {
		return step.Skip(stepAPIServe, "the descriptor declares no runtime.api.serve")
	}
	command, err := process.NewCommand(argv, l.Options().Env, l.Cwd())
	if err != nil {
		return step.Fail(stepAPIServe, err.Error())
	}
	command.SysProcAttr = process.OwnGroup()
	defer endServe(command)
	ctx, cancel := context.WithTimeout(ctx, l.Options().ServeWindow)
	defer cancel()
	conn, err := l.Runtime().Serving.OpenServe(ctx, command)
	if err != nil {
		return step.Fail(stepAPIServe, err.Error())
	}
	return closeConn(conn, l.Descriptor().Runtime.API.Handshake.Call+" answered over the stdio of "+strings.Join(argv, " "))
}

func dialAPI(
	ctx context.Context,
	l Host,
) step.Outcome {
	if l.Descriptor().Runtime.API.Delivery == api.DeliveryHTTP {
		return step.Skip(stepAPIServe, "http delivery opens no connection before its first request")
	}
	ctx, cancel := context.WithTimeout(ctx, l.Options().ServeWindow)
	defer cancel()
	conn, err := l.Runtime().Serving.OpenEndpoint(ctx, l.TemplateCtx(filepath.Join(l.Scratch(), serveDirName)))
	if err != nil {
		return step.Fail(stepAPIServe, err.Error())
	}
	return closeConn(conn, l.Descriptor().Runtime.API.Handshake.Call+" answered over the endpoint runtime.api.connect names")
}

func closeConn(
	conn io.Closer,
	answered string,
) step.Outcome {
	if err := conn.Close(); err != nil {
		return step.Fail(stepAPIServe, "close: "+err.Error())
	}
	return step.Pass(stepAPIServe, answered)
}

func endServe(command *exec.Cmd) {
	if command.Process == nil {
		return
	}
	if err := process.KillGroup(command); err != nil {
		slog.Warn("conform: kill serve", "err", err)
	}
	var exitErr *exec.ExitError
	if err := command.Wait(); err != nil && !errors.As(err, &exitErr) {
		slog.Warn("conform: reap serve", "err", err)
	}
}
