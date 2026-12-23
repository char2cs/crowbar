package lease

import (
	"context"
	"sync"
	"time"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/lapse"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/fact"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type Keeper struct {
	rows  store.Operations
	clock fact.Clock

	mu    sync.Mutex
	holds map[string]int
}

func New(
	rows store.Operations,
	clock fact.Clock,
) *Keeper {
	return &Keeper{rows: rows, clock: clock, holds: map[string]int{}}
}

func (l *Keeper) Hold(
	id string,
) (
	release func(),
) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.holds[id]++
	return sync.OnceFunc(func() { l.drop(id) })
}

func (l *Keeper) drop(
	id string,
) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.holds[id]--
	if l.holds[id] == 0 {
		delete(l.holds, id)
	}
}

func (l *Keeper) held(
	id string,
) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.holds[id] > 0
}

func (l *Keeper) Renew(
	ctx context.Context,
	id string,
) (
	domainoperation.Operation,
	error,
) {
	return Renew(ctx, l.rows, l.clock, id)
}

func (l *Keeper) Lapse(
	ctx context.Context,
	id string,
	failure problem.Problem,
) (
	domainoperation.Operation,
	error,
) {
	return lapse.Lapse(ctx, l.rows, l.clock, id, failure)
}

func (l *Keeper) LapseAllOpen(
	ctx context.Context,
	reason string,
) error {
	return lapse.AllOpen(ctx, l.rows, l.clock, reason)
}

func (l *Keeper) Expire(
	ctx context.Context,
	now time.Time,
) error {
	return expire(ctx, l.rows, now, l.held)
}

func (l *Keeper) CountExpired(
	ctx context.Context,
	now time.Time,
) (
	int,
	error,
) {
	return CountExpired(ctx, l.rows, now)
}
