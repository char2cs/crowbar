package wacogo

import (
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const (
	mebibyte = 1 << 20

	GlobalMemoryBudget    uint64 = 512 * mebibyte
	DefaultInstanceMemory uint64 = 64 * mebibyte
	admissionReserve      uint64 = 2 * mebibyte

	memoryUnavailableMessage = "memory"
)

var ErrMemoryUnavailable = problem.New(problem.Unavailable, memoryUnavailableMessage)

type MemoryBudget struct {
	mu        sync.Mutex
	limit     uint64
	used      uint64
	instances int
	unmaps    uint64
}

func NewMemoryBudget(limit uint64) (budget *MemoryBudget) {
	return &MemoryBudget{limit: limit}
}

func (budget *MemoryBudget) Admit(
	instanceLimit uint64,
) (
	account *MemoryAccount,
	err error,
) {
	if !budget.exchange(0, admissionReserve) {
		return nil, ErrMemoryUnavailable
	}
	budget.mu.Lock()
	budget.instances++
	budget.mu.Unlock()
	return &MemoryAccount{
		budget:   budget,
		limit:    instanceLimit,
		reserved: admissionReserve,
	}, nil
}

func (budget *MemoryBudget) Stats() (stats MemoryStats) {
	budget.mu.Lock()
	defer budget.mu.Unlock()
	return MemoryStats{
		Limit:     budget.limit,
		Used:      budget.used,
		Instances: budget.instances,
		Unmaps:    budget.unmaps,
	}
}

func (budget *MemoryBudget) unmapFailed() {
	budget.mu.Lock()
	defer budget.mu.Unlock()
	budget.unmaps++
}

func (budget *MemoryBudget) exchange(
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

func (budget *MemoryBudget) release() {
	budget.mu.Lock()
	defer budget.mu.Unlock()
	budget.instances--
}
