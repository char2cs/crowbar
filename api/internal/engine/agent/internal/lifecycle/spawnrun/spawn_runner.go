package spawnrun

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/assemble"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/launch"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/prepare"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/spawnport"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/surface"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type SpawnRunner struct {
	holds       *thread.LiveHolds
	phases      *thread.LivePhases
	Records     spawnport.SpawnRecords
	Providers   spawnport.SpawnProviders
	descriptors spawnport.SpawnDescriptors
	Prepare     *prepare.SpawnPrepare
	Assemble    *assemble.SpawnAssemble
	Launcher    *SpawnLauncher
	Failure     *SpawnFailure
}

func NewSpawnRunner(
	holds *thread.LiveHolds,
	phases *thread.LivePhases,
	records spawnport.SpawnRecords,
	providers spawnport.SpawnProviders,
	descriptors spawnport.SpawnDescriptors,
	prepare *prepare.SpawnPrepare,
	assemble *assemble.SpawnAssemble,
	launcher *SpawnLauncher,
	failure *SpawnFailure,
) *SpawnRunner {
	return &SpawnRunner{
		holds: holds, phases: phases, Records: records, Providers: providers, descriptors: descriptors,
		Prepare: prepare, Assemble: assemble, Launcher: launcher, Failure: failure,
	}
}

func (s *SpawnRunner) Start(
	ctx context.Context,
	threadID string,
	providerID string,
) (
	string,
	error,
) {
	return s.underHold(ctx, threadID, "start runner", func(
		record thread.Record,
	) (
		string,
		error,
	) {
		return s.startLocked(ctx, record, providerID)
	})
}

func (s *SpawnRunner) Open(
	ctx context.Context,
	threadID string,
	providerID string,
) (
	string,
	error,
) {
	return s.underHold(ctx, threadID, "open thread", func(
		record thread.Record,
	) (
		string,
		error,
	) {
		return s.openLocked(ctx, record, providerID)
	})
}

func (s *SpawnRunner) Spawn(
	ctx context.Context,
	threadID string,
	providerID string,
	in launch.SpawnInput,
) (
	string,
	error,
) {
	ctx = context.WithoutCancel(ctx)
	runnerID := newRunnerID(in.RunnerID)
	started, err := s.spawn(ctx, threadID, providerID, runnerID, in)
	s.Failure.Record(ctx, threadID, runnerID, err)
	return started, err
}

func (s *SpawnRunner) spawn(
	ctx context.Context,
	threadID string,
	providerID string,
	runnerID string,
	in launch.SpawnInput,
) (
	string,
	error,
) {
	prepared, err := s.Prepare.Run(ctx, threadID, providerID, runnerID, in)
	if err != nil {
		return "", err
	}
	assembled, err := s.Assemble.Run(ctx, prepared)
	if err != nil {
		return "", err
	}
	return s.Launcher.Run(ctx, prepared, assembled)
}

func (s *SpawnRunner) underHold(
	ctx context.Context,
	threadID string,
	operation string,
	launch func(thread.Record) (string, error),
) (
	string,
	error,
) {
	hold, _, err := s.holds.Acquire(ctx, threadID)
	if err != nil {
		return "", fmt.Errorf("lifecycle: %s: %w", operation, err)
	}
	defer hold.Release()
	record, err := s.Records.Get(ctx, threadID)
	if err != nil {
		return "", fmt.Errorf("lifecycle: %s: thread: %w", operation, err)
	}
	return launch(record)
}

func (s *SpawnRunner) openLocked(
	ctx context.Context,
	record thread.Record,
	providerID string,
) (
	string,
	error,
) {
	if err := s.Providers.RequireEnabled(ctx, providerID); err != nil {
		return "", err
	}
	d, err := s.descriptors.Get(ctx, providerID)
	if err != nil {
		return "", err
	}
	if surface.ForSpawn(d, record.Surface) != model.SurfaceTerminal {
		return "", nil
	}
	return s.startLocked(ctx, record, providerID)
}

func (s *SpawnRunner) startLocked(
	ctx context.Context,
	record thread.Record,
	providerID string,
) (
	string,
	error,
) {
	defer s.phases.Enter(ctx, record.ID, thread.PhaseStarting)()
	return s.Spawn(ctx, record.ID, providerID, launch.SpawnInput{})
}

func newRunnerID(
	preallocated string,
) string {
	if preallocated != "" {
		return preallocated
	}
	return uuid.NewString()
}
