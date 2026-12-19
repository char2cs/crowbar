package starter

import (
	"context"
	"fmt"
	"os"
	"sync"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/fault/boot"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/boom"
)

const engineLog = "engine log"

type Starter struct {
	guard     sync.Mutex
	StartErr  error
	FailAfter int
	Health    error
	StopErr   error
	Engines   []*StubEngine
	Specs     []engine.Spec
}

func (s *Starter) Start(
	_ context.Context,
	spec engine.Spec,
	address string,
) (
	started boot.Engine,
	err error,
) {
	s.guard.Lock()
	defer s.guard.Unlock()
	s.Specs = append(s.Specs, spec)
	if s.StartErr != nil {
		return nil, s.StartErr
	}
	if s.FailAfter > 0 && len(s.Specs) > s.FailAfter {
		return nil, boom.Err
	}
	if err = os.WriteFile(spec.Home.LogPath(), []byte(engineLog), 0o600); err != nil {
		return nil, fmt.Errorf("start: write engine log: %w", err)
	}
	stub := &StubEngine{Addr: address, HealthErr: s.Health, StopErr: s.StopErr}
	s.Engines = append(s.Engines, stub)
	return stub, nil
}

func (s *Starter) Started() int {
	s.guard.Lock()
	defer s.guard.Unlock()
	return len(s.Engines)
}
