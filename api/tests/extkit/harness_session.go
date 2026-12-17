package extkit

import (
	"context"
	"errors"
	"fmt"
)

type HarnessSession struct {
	config HarnessConfig
	home   HarnessHome
	cli    HarnessCLI
	engine *HarnessEngine
	client HarnessClient
}

func Open(
	ctx context.Context,
	config HarnessConfig,
	dir string,
) (
	session *HarnessSession,
	err error,
) {
	home, err := NewHome(dir, config.HomeEnv)
	if err != nil {
		return nil, fmt.Errorf("open session: %w", err)
	}
	session = &HarnessSession{config: config, home: home, cli: NewHarnessCLI(config.Binary, home)}
	if err = session.boot(ctx); err != nil {
		return nil, fmt.Errorf("open session: %w", err)
	}
	return session, nil
}

func (s *HarnessSession) Package() string {
	return s.config.Package
}

func (s *HarnessSession) Home() HarnessHome {
	return s.home
}

func (s *HarnessSession) Engine() *HarnessEngine {
	return s.engine
}

func (s *HarnessSession) Restart(
	ctx context.Context,
) error {
	if err := s.halt(ctx); err != nil {
		return fmt.Errorf("restart: %w", err)
	}
	if err := s.boot(ctx); err != nil {
		return fmt.Errorf("restart: %w", err)
	}
	return nil
}

func (s *HarnessSession) Close(
	ctx context.Context,
) error {
	return s.halt(ctx)
}

func (s *HarnessSession) boot(
	ctx context.Context,
) (
	err error,
) {
	if err = s.awaitPreviousReleased(ctx); err != nil {
		return err
	}
	engine, err := Start(ctx, s.config.Binary, s.home)
	if err != nil {
		return err
	}
	client, err := NewHarnessClient(engine.Address())
	if err == nil {
		err = client.Health(ctx)
	}
	if err != nil {
		return errors.Join(err, engine.Stop(context.WithoutCancel(ctx)))
	}
	s.engine, s.client = engine, client
	return nil
}

func (s *HarnessSession) halt(
	ctx context.Context,
) error {
	s.client.Close()
	return s.engine.Stop(ctx)
}
