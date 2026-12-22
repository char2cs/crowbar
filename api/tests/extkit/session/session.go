package session

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/extkit/session/cli"
	"github.com/char2cs/crowbar/api/tests/extkit/session/client"
	"github.com/char2cs/crowbar/api/tests/extkit/session/config"
	"github.com/char2cs/crowbar/api/tests/extkit/session/engine"
)

type Session struct {
	config config.Config
	home   config.Home
	cli    cli.CLI
	engine *engine.Engine
	client client.Client
}

func Open(
	ctx context.Context,
	cfg config.Config,
	dir string,
) (
	sess *Session,
	err error,
) {
	homeDir, err := config.NewHome(dir, cfg.HomeEnv)
	if err != nil {
		return nil, fmt.Errorf("open session: %w", err)
	}
	sess = &Session{config: cfg, home: homeDir, cli: cli.New(cfg.Binary, homeDir)}
	if err = sess.Boot(ctx); err != nil {
		return nil, fmt.Errorf("open session: %w", err)
	}
	return sess, nil
}

func (s *Session) Package() string {
	return s.config.Package
}

func (s *Session) Home() config.Home {
	return s.home
}

func (s *Session) Engine() *engine.Engine {
	return s.engine
}

func (s *Session) Client() client.Client {
	return s.client
}

func (s *Session) CLI() cli.CLI {
	return s.cli
}

func (s *Session) Restart(
	ctx context.Context,
) error {
	if err := s.halt(ctx); err != nil {
		return fmt.Errorf("restart: %w", err)
	}
	if err := s.Boot(ctx); err != nil {
		return fmt.Errorf("restart: %w", err)
	}
	return nil
}

func (s *Session) Close(
	ctx context.Context,
) error {
	return s.halt(ctx)
}

func (s *Session) Boot(
	ctx context.Context,
) (
	err error,
) {
	if err = s.awaitPreviousReleased(ctx); err != nil {
		return err
	}
	daemon, err := engine.Start(ctx, s.config.Binary, s.home)
	if err != nil {
		return err
	}
	caller, err := client.New(daemon.Address())
	if err == nil {
		err = caller.Health(ctx)
	}
	if err != nil {
		return errors.Join(err, daemon.Stop(context.WithoutCancel(ctx)))
	}
	s.engine, s.client = daemon, caller
	return nil
}

func (s *Session) halt(
	ctx context.Context,
) error {
	s.client.Close()
	return s.engine.Stop(ctx)
}
