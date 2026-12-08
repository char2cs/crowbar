package conform

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

const (
	stepAPIServe = "api_serve"
	serveDirName = "serve"
)

func (l *live) apiServe(ctx context.Context) Step {
	if !isAPITransport(l.descriptor) {
		return skip(stepAPIServe, "not an api-transport provider")
	}
	if l.runtime.Argv.APIDialed() {
		return l.apiDial(ctx)
	}
	argv, declared := l.runtime.Argv.APIServeArgv(l.templateCtx(filepath.Join(l.scratch, serveDirName)))
	if !declared {
		return skip(stepAPIServe, "the descriptor declares no runtime.api.serve")
	}
	command, err := newCommand(argv, l.opts.Env, l.cwd)
	if err != nil {
		return fail(stepAPIServe, err.Error())
	}
	command.SysProcAttr = ownGroup()
	defer endServe(command)
	ctx, cancel := context.WithTimeout(ctx, l.opts.ServeWindow)
	defer cancel()
	conn, err := l.runtime.Serving.OpenServe(ctx, command)
	if err != nil {
		return fail(stepAPIServe, err.Error())
	}
	return closeConn(conn, l.descriptor.Runtime.API.Handshake.Call+" answered over the stdio of "+strings.Join(argv, " "))
}

func (l *live) apiDial(ctx context.Context) Step {
	if l.descriptor.Runtime.API.Delivery == spec.APIDeliveryHTTP {
		return skip(stepAPIServe, "http delivery opens no connection before its first request")
	}
	ctx, cancel := context.WithTimeout(ctx, l.opts.ServeWindow)
	defer cancel()
	conn, err := l.runtime.Serving.OpenEndpoint(ctx, l.templateCtx(filepath.Join(l.scratch, serveDirName)))
	if err != nil {
		return fail(stepAPIServe, err.Error())
	}
	return closeConn(conn, l.descriptor.Runtime.API.Handshake.Call+" answered over the endpoint runtime.api.connect names")
}

func closeConn(
	conn io.Closer,
	answered string,
) Step {
	if err := conn.Close(); err != nil {
		return fail(stepAPIServe, "close: "+err.Error())
	}
	return pass(stepAPIServe, answered)
}

func endServe(command *exec.Cmd) {
	if command.Process == nil {
		return
	}
	if err := killGroup(command); err != nil {
		slog.Warn("conform: kill serve", "err", err)
	}
	var exitErr *exec.ExitError
	if err := command.Wait(); err != nil && !errors.As(err, &exitErr) {
		slog.Warn("conform: reap serve", "err", err)
	}
}
