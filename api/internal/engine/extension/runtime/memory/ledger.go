package memory

import (
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const (
	mebibyte = 1 << 20

	GlobalLimit          uint64 = 512 * mebibyte
	DefaultInstanceLimit uint64 = 64 * mebibyte
	admissionReserve     uint64 = 2 * mebibyte

	memoryUnavailableMessage = "memory"
)

var ErrUnavailable = problem.New(problem.Unavailable, memoryUnavailableMessage)

type ledger struct {
	mu        sync.Mutex
	limit     uint64
	used      uint64
	instances int
	unmaps    uint64
}

func NewBudget(limit uint64) (budget Budget) {
	return &ledger{limit: limit}
}

func (budget *ledger) Admit(
	instanceLimit uint64,
) (
	account Account,
	err error,
) {
	if !budget.exchange(0, admissionReserve) {
		return nil, ErrUnavailable
	}
	budget.mu.Lock()
	budget.instances++
	budget.mu.Unlock()
	return &lease{
		budget:   budget,
		limit:    instanceLimit,
		reserved: admissionReserve,
	}, nil
}

func (budget *ledger) Stats() (stats Stats) {
	budget.mu.Lock()
	defer budget.mu.Unlock()
	return Stats{
		Limit:     budget.limit,
		Used:      budget.used,
		Instances: budget.instances,
		Unmaps:    budget.unmaps,
	}
}

func (budget *ledger) unmapFailed() {
	budget.mu.Lock()
	defer budget.mu.Unlock()
	budget.unmaps++
}

func (budget *ledger) exchange(
	previous uint64,
	next uint64,
) (
	applied bool,
) {
	budget.mu.Lock()
	defer budget.mu.Unlock()
	updated := budget.used - previous + next
	if next > previous && updated > budget.limit {
		return false
	}
	budget.used = updated
	return true
}

func (budget *ledger) release() {
	budget.mu.Lock()
	defer budget.mu.Unlock()
	budget.instances--
}
