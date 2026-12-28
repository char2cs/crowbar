package courier

import (
	"context"
	"slices"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type queue struct {
	carrier Carrier
	sent    chan struct{}
	mu      sync.Mutex
	waiting map[extension.ID][]Errand
	served  map[extension.ID]struct{}
}

func (q *queue) Send(
	errands ...Errand,
) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for _, errand := range errands {
		q.line(errand)
	}
	select {
	case q.sent <- struct{}{}:
	default:
	}
}

func (q *queue) line(
	errand Errand,
) {
	waiting := q.waiting[errand.Extension]
	if slices.Contains(waiting, errand) {
		return
	}
	q.waiting[errand.Extension] = append(waiting, errand)
}

func (q *queue) Run(
	ctx context.Context,
) {
	var serving sync.WaitGroup
	defer serving.Wait()
	for {
		q.attend(ctx, &serving)
		select {
		case <-ctx.Done():
			return
		case <-q.sent:
		}
	}
}

func (q *queue) attend(
	ctx context.Context,
	serving *sync.WaitGroup,
) {
	for _, owner := range q.unserved() {
		serving.Go(func() { q.serve(ctx, owner) })
	}
}

func (q *queue) unserved() (
	owners []extension.ID,
) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for owner := range q.waiting {
		if _, held := q.served[owner]; held {
			continue
		}
		q.served[owner] = struct{}{}
		owners = append(owners, owner)
	}
	return owners
}

func (q *queue) serve(
	ctx context.Context,
	owner extension.ID,
) {
	for ctx.Err() == nil {
		errand, found := q.take(owner)
		if !found {
			return
		}
		q.carrier.Carry(ctx, errand)
	}
}

func (q *queue) take(
	owner extension.ID,
) (
	next Errand,
	found bool,
) {
	q.mu.Lock()
	defer q.mu.Unlock()
	line := q.waiting[owner]
	if len(line) == 0 {
		delete(q.waiting, owner)
		delete(q.served, owner)
		return next, false
	}
	q.waiting[owner] = line[1:]
	return line[0], true
}

func New(
	carrier Carrier,
) Courier {
	line := &queue{
		carrier: carrier,
		sent:    make(chan struct{}, 1),
		waiting: map[extension.ID][]Errand{},
		served:  map[extension.ID]struct{}{},
	}
	return Courier{Sender: line, Runner: line}
}
