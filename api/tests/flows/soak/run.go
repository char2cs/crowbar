package soak

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/harness"
	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/reconnect"
	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/sampler"
	"github.com/char2cs/crowbar/api/tests/flows/storm"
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
	rig, err := storm.Start(bootCtx, storm.Config{Binary: config.Binary, Tables: config.Tables, Workdir: config.Workdir, Provider: config.Script})
	if err != nil {
		return nil, fmt.Errorf("run: %w", err)
	}
	defer func() { err = errors.Join(err, rig.Stop(context.WithoutCancel(ctx))) }()
	endpoint, err := rig.Endpoint()
	if err != nil {
		return nil, fmt.Errorf("run: %w", err)
	}
	flow := harness.Flow{Caller: reconnect.Bound{Transport: rig}, Clock: clock}
	flow.Reconnect = reconnect.Reconnector(rig, endpoint, filepath.Join(config.Workdir, captureName))
	if flow.Targets, err = Prepare(bootCtx, config, flow); err != nil {
		return nil, fmt.Errorf("run: %w", err)
	}
	quiet := &Quiet{}
	load := NewLoad(flow)
	load.Cycles = quiet.Wrap(load.Cycles)
	return measure(ctx, sampler.PlanWindow(config.Duration), load, quiet, sampler.NewProbe(endpoint, sampler.PS, clock), clock)
}

func measure(
	ctx context.Context,
	window sampler.Window,
	load Load,
	quiet *Quiet,
	probe sampler.Probe,
	clock harness.Clock,
) (
	series sampler.Series,
	err error,
) {
	runCtx, cancel := context.WithTimeout(ctx, window.Duration)
	defer cancel()
	loaded := make(chan error, 1)
	go func() { loaded <- load.Run(runCtx) }()
	series, sampleErr := sampleUntilDone(ctx, runCtx.Done(), quiet, probe, window.Interval(), clock)
	cancel()
	return series, errors.Join(sampleErr, <-loaded)
}

func sampleUntilDone(
	ctx context.Context,
	finished <-chan struct{},
	quiet *Quiet,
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
		sample, sampleErr := quiet.Sample(ctx, probe)
		if sampleErr != nil {
			return series, fmt.Errorf("sample: %w", sampleErr)
		}
		series = append(series, sample)
		select {
		case <-ticks:
		case <-finished:
			return finalSample(ctx, quiet, probe, series)
		}
	}
}

func finalSample(
	ctx context.Context,
	quiet *Quiet,
	probe sampler.Probe,
	series sampler.Series,
) (
	sampler.Series,
	error,
) {
	sample, err := quiet.Sample(ctx, probe)
	if err != nil {
		return series, fmt.Errorf("sample: %w", err)
	}
	return append(series, sample), nil
}
