package spawnrun

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnflow"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnstep"

	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/progress"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnport"
)

type running struct {
	holds       lease.Holds
	phases      progress.Phases
	records     spawnport.SpawnRecords
	providers   spawnport.SpawnProviders
	descriptors spawnport.SpawnDescriptors
	prepare     func(ctx context.Context, threadID, providerID, runnerID string, in spawnstep.SpawnInput) (spawnflow.SpawnPrepared, error)
	assemble    func(ctx context.Context, prepared spawnflow.SpawnPrepared) (spawnflow.SpawnAssembled, error)
	launch      func(ctx context.Context, prepared spawnflow.SpawnPrepared, assembled spawnflow.SpawnAssembled) (string, error)
	failure     func(ctx context.Context, threadID, runnerID string, spawnErr error)
}

func NewSpawnRunner(
	holds lease.Holds,
	phases progress.Phases,
	records spawnport.SpawnRecords,
	providers spawnport.SpawnProviders,
	descriptors spawnport.SpawnDescriptors,
	prepare func(ctx context.Context, threadID, providerID, runnerID string, in spawnstep.SpawnInput) (spawnflow.SpawnPrepared, error),
	assemble func(ctx context.Context, prepared spawnflow.SpawnPrepared) (spawnflow.SpawnAssembled, error),
	launch func(ctx context.Context, prepared spawnflow.SpawnPrepared, assembled spawnflow.SpawnAssembled) (string, error),
	failure func(ctx context.Context, threadID, runnerID string, spawnErr error),
) SpawnRunner {
	return &running{
		holds: holds, phases: phases, records: records, providers: providers, descriptors: descriptors,
		prepare: prepare, assemble: assemble, launch: launch, failure: failure,
	}
}

func (s *running) Start(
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

func (s *running) Open(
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

func (s *running) Spawn(
	ctx context.Context,
	threadID string,
	providerID string,
	in spawnstep.SpawnInput,
) (
	string,
	error,
) {
	ctx = context.WithoutCancel(ctx)
	runnerID := newRunnerID(in.RunnerID)
	started, err := s.spawn(ctx, threadID, providerID, runnerID, in)
	s.failure(ctx, threadID, runnerID, err)
	return started, err
}

func (s *running) spawn(
	ctx context.Context,
	threadID string,
	providerID string,
	runnerID string,
	in spawnstep.SpawnInput,
) (
	string,
	error,
) {
	prepared, err := s.prepare(ctx, threadID, providerID, runnerID, in)
	if err != nil {
		return "", err
	}
	assembled, err := s.assemble(ctx, prepared)
	if err != nil {
		return "", err
	}
	return s.launch(ctx, prepared, assembled)
}

func (s *running) underHold(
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

func (s *running) openLocked(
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
	if spawnstep.ForSpawn(d, record.Surface) != model.SurfaceTerminal {
		return "", nil
	}
	return s.startLocked(ctx, record, providerID)
}

func (s *running) startLocked(
	ctx context.Context,
	record modelrecord.Record,
	providerID string,
) (
	string,
	error,
) {
	defer s.phases.Enter(ctx, record.ID, model.PhaseStarting)()
	return s.Spawn(ctx, record.ID, providerID, spawnstep.SpawnInput{})
}

func newRunnerID(
	preallocated string,
) string {
	if preallocated != "" {
		return preallocated
	}
	return uuid.NewString()
}
