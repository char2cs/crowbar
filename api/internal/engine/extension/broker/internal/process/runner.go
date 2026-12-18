package process

import (
	"context"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/clock"
	brokermodel "github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

const nulByte = "\x00"

type Runner struct {
	programs processPrograms
	env      []string
	limits   brokermodel.Limits
	clock    clock.Clock
	log      *slog.Logger
	slots    *processSlots
	redactor processRedactor
	records  *recordStore
	liveMu   sync.Mutex
	live     map[*Process]struct{}
}

func New(
	programs processPrograms,
	env []string,
	limits brokermodel.Limits,
	clock clock.Clock,
	runDir string,
	log *slog.Logger,
) (
	runner *Runner,
	err error,
) {
	redactor, err := newRedactor()
	if err != nil {
		return nil, err
	}
	records, err := newRecordStore(runDir)
	if err != nil {
		return nil, err
	}
	return &Runner{
		programs: programs,
		env:      env,
		limits:   limits,
		clock:    clock,
		log:      log,
		slots:    newSlots(limits.PerOwner, limits.Total),
		redactor: redactor,
		records:  records,
		live:     make(map[*Process]struct{}),
	}, nil
}

func (r *Runner) Run(
	ctx context.Context,
	spec brokermodel.Spec,
) (
	proc *Process,
	err error,
) {
	timeout, dir, err := r.prepare(spec)
	if err != nil {
		return nil, err
	}
	err = r.slots.acquire(ctx, spec.Owner, laneOf(spec.Origin))
	if err != nil {
		return nil, err
	}
	proc, err = r.launch(ctx, spec, dir, timeout)
	if err != nil {
		r.slots.release(spec.Owner)
		return nil, err
	}
	return proc, nil
}

func (r *Runner) prepare(
	spec brokermodel.Spec,
) (
	timeout time.Duration,
	dir string,
	err error,
) {
	if hasNul(spec) {
		return 0, "", model.Invalid{Reason: "program and arguments cannot contain NUL"}
	}
	timeout, err = clampTimeout(r.limits, spec.Timeout)
	if err != nil {
		return 0, "", err
	}
	dir, err = workdir(spec.Dir, spec.Roots)
	if err != nil {
		return 0, "", err
	}
	return timeout, dir, nil
}

func hasNul(
	spec brokermodel.Spec,
) (
	found bool,
) {
	hasNulByte := func(text string) bool { return strings.Contains(text, nulByte) }
	return hasNulByte(spec.Program) ||
		hasNulByte(spec.Dir) ||
		slices.ContainsFunc(spec.Args, hasNulByte) ||
		slices.ContainsFunc(spec.Env, hasNulByte)
}
