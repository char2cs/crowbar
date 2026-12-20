package spawnrun

import (
	"context"
	"fmt"

	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/progress"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/assemble"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/launch"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/prepare"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/spawnport"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/surface"
)

type SpawnRunner interface {
	Start(
		ctx context.Context,
		threadID string,
		providerID string,
	) (
		string,
		error,
	)
	Open(
		ctx context.Context,
		threadID string,
		providerID string,
	) (
		string,
		error,
	)
	Spawn(
		ctx context.Context,
		threadID string,
		providerID string,
		in launch.SpawnInput,
	) (
		string,
		error,
	)
}

type spawnRunner struct {
	holds       *lease.Holds
	phases      *progress.Phases
	records     spawnport.SpawnRecords
	providers   spawnport.SpawnProviders
	descriptors spawnport.SpawnDescriptors
	prepare     prepare.SpawnPrepare
	assemble    assemble.SpawnAssemble
	launcher    SpawnLauncher
	failure     SpawnFailure
}

func NewSpawnRunner(
	holds *lease.Holds,
	phases *progress.Phases,
	records spawnport.SpawnRecords,
	providers spawnport.SpawnProviders,
	descriptors spawnport.SpawnDescriptors,
	prepare prepare.SpawnPrepare,
	assemble assemble.SpawnAssemble,
	launcher SpawnLauncher,
	failure SpawnFailure,
) SpawnRunner {
	return &spawnRunner{
		holds: holds, phases: phases, records: records, providers: providers, descriptors: descriptors,
		prepare: prepare, assemble: assemble, launcher: launcher, failure: failure,
	}
}

func (s *spawnRunner) Start(
	ctx context.Context,
	threadID string,
	providerID string,
) (
	string,
	error,
) {
	return s.underHold(ctx, threadID, "start runner", func(
		record modelrecord.Record,
	) (
		string,
		error,
	) {
		return s.startLocked(ctx, record, providerID)
	})
}

func (s *spawnRunner) Open(
	ctx context.Context,
	threadID string,
	providerID string,
) (
	string,
	error,
) {
	return s.underHold(ctx, threadID, "open thread", func(
		record modelrecord.Record,
	) (
		string,
		error,
	) {
		return s.openLocked(ctx, record, providerID)
	})
}

func (s *spawnRunner) Spawn(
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
	s.failure.Record(ctx, threadID, runnerID, err)
	return started, err
}

func (s *spawnRunner) spawn(
	ctx context.Context,
	threadID string,
	providerID string,
	runnerID string,
	in launch.SpawnInput,
) (
	string,
	error,
) {
	prepared, err := s.prepare.Run(ctx, threadID, providerID, runnerID, in)
	if err != nil {
		return "", err
	}
	assembled, err := s.assemble.Run(ctx, prepared)
	if err != nil {
		return "", err
	}
	return s.launcher.Run(ctx, prepared, assembled)
}

func (s *spawnRunner) underHold(
	ctx context.Context,
	threadID string,
	operation string,
	launch func(modelrecord.Record) (string, error),
) (
	string,
	error,
) {
	hold, _, err := s.holds.Acquire(ctx, threadID)
	if err != nil {
		return "", fmt.Errorf("lifecycle: %s: %w", operation, err)
	}
	defer hold.Release()
	record, err := s.records.Get(ctx, threadID)
	if err != nil {
		return "", fmt.Errorf("lifecycle: %s: thread: %w", operation, err)
	}
	return launch(record)
}

func (s *spawnRunner) openLocked(
	ctx context.Context,
	record modelrecord.Record,
	providerID string,
) (
	string,
	error,
) {
	if err := s.providers.RequireEnabled(ctx, providerID); err != nil {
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

func (s *spawnRunner) startLocked(
	ctx context.Context,
	record modelrecord.Record,
	providerID string,
) (
	string,
	error,
) {
	defer s.phases.Enter(ctx, record.ID, model.PhaseStarting)()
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
