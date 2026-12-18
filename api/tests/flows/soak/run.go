package soak

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/harness"
	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/load"
	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/prepare"
	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/quiet"
	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/reconnect"
	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/sampler"
	"github.com/char2cs/crowbar/api/tests/flows/storm/rig"
)

const (
	bootDeadline = 2 * time.Minute
	captureName  = "soak-stream.jsonl"
)

func Run(
	ctx context.Context,
	config Config,
	clock harness.Clock,
) (
	series sampler.Series,
	err error,
) {
	bootCtx, cancel := context.WithTimeout(ctx, bootDeadline)
	defer cancel()
	host, err := rig.Start(bootCtx, rig.Config{Binary: config.Binary, Tables: config.Tables, Workdir: config.Workdir, Provider: config.Script})
	if err != nil {
		return nil, fmt.Errorf("run: %w", err)
	}
	defer func() { err = errors.Join(err, host.Stop(context.WithoutCancel(ctx))) }()
	endpoint, err := host.Endpoint()
	if err != nil {
		return nil, fmt.Errorf("run: %w", err)
	}
	flow := harness.Flow{Caller: reconnect.Bound{Transport: host}, Clock: clock}
	flow.Reconnect = reconnect.New(host, endpoint, filepath.Join(config.Workdir, captureName))
	if flow.Targets, err = prepare.Targets(bootCtx, config.Workdir, config.Fixture, flow); err != nil {
		return nil, fmt.Errorf("run: %w", err)
	}
	gate := &quiet.Quiet{}
	work := load.NewLoad(flow)
	work.Cycles = gate.Wrap(work.Cycles)
	return measure(ctx, sampler.PlanWindow(config.Duration), work, gate, sampler.NewProbe(endpoint, sampler.PS, clock), clock)
}

func measure(
	ctx context.Context,
	window sampler.Window,
	work load.Load,
	gate *quiet.Quiet,
	probe sampler.Probe,
	clock harness.Clock,
) (
	series sampler.Series,
	err error,
) {
	runCtx, cancel := context.WithTimeout(ctx, window.Duration)
	defer cancel()
	loaded := make(chan error, 1)
	go func() { loaded <- work.Run(runCtx) }()
	series, sampleErr := sampleUntilDone(ctx, runCtx.Done(), gate, probe, window.Interval(), clock)
	cancel()
	return series, errors.Join(sampleErr, <-loaded)
}

func sampleUntilDone(
	ctx context.Context,
	finished <-chan struct{},
	gate *quiet.Quiet,
	probe sampler.Probe,
	every time.Duration,
	clock harness.Clock,
) (
	series sampler.Series,
	err error,
) {
	ticks, stop := clock.Ticker(every)
	defer stop()
	for {
		sample, sampleErr := gate.Sample(ctx, probe)
		if sampleErr != nil {
			return series, fmt.Errorf("sample: %w", sampleErr)
		}
		series = append(series, sample)
		select {
		case <-ticks:
		case <-finished:
			return finalSample(ctx, gate, probe, series)
		}
	}
}

func finalSample(
	ctx context.Context,
	gate *quiet.Quiet,
	probe sampler.Probe,
	series sampler.Series,
) (
	sampler.Series,
	error,
) {
	sample, err := gate.Sample(ctx, probe)
	if err != nil {
		return series, fmt.Errorf("sample: %w", err)
	}
	return append(series, sample), nil
}
