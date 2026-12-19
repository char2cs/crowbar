package server

import (
	"context"
	"errors"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/server/internal/transport"
)

var ErrClosed = errors.New("server: closed")

var ErrNoSpawn = errors.New("server: no spawn closure")

var ErrReplaced = errors.New("server: transport replaced")

func New(
	ctx context.Context,
	command string,
	args []string,
	dir string,
	initOptions map[string]any,
) (
	*Session,
	error,
) {
	s := newSession(initOptions)
	s.spawn = transport.Command(command, args, dir, s.handleProcessExit)
	conn, err := s.spawn(ctx)
	if err != nil {
		return nil, err
	}
	s.swapTransport(conn)
	return s, nil
}
