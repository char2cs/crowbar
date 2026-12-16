package wacogo

import (
	"math"
	"sync"

	"github.com/tetratelabs/wazero/experimental"
	"golang.org/x/sys/unix"
)

type MemoryAccount struct {
	mu       sync.Mutex
	budget   *MemoryBudget
	limit    uint64
	reserved uint64
	used     uint64
	closed   bool
	retired  [][]byte
}

func (account *MemoryAccount) Allocate(
	capacity uint64,
	maximum uint64,
) (
	memory experimental.LinearMemory,
) {
	return &memoryLinear{account: account, reserve: min(maximum, account.limit, math.MaxInt32)}
}

func (account *MemoryAccount) Used() (used uint64) {
	account.mu.Lock()
	defer account.mu.Unlock()
	return account.used
}

func (account *MemoryAccount) Close() {
	account.mu.Lock()
	defer account.mu.Unlock()
	if account.closed {
		return
	}
	account.closed = true
	previous := account.charge()
	account.reserved = 0
	account.budget.exchange(previous, account.charge())
	account.budget.release()
	for _, region := range account.retired {
		account.unmapped(unix.Munmap(region))
	}
	account.retired = nil
}

func (account *MemoryAccount) retire(
	region []byte,
) {
	account.mu.Lock()
	defer account.mu.Unlock()
	if account.closed {
		account.unmapped(unix.Munmap(region))
		return
	}
	account.retired = append(account.retired, region)
}

func (account *MemoryAccount) resize(
	previous uint64,
	next uint64,
) (
	applied bool,
) {
	account.mu.Lock()
	defer account.mu.Unlock()
	used := account.used - previous + next
	if used > account.limit {
		return false
	}
	before := account.charge()
	account.used = used
	if account.budget.exchange(before, account.charge()) {
		return true
	}
	account.used = used + previous - next
	return false
}

func (account *MemoryAccount) unmapped(err error) {
	if err != nil {
		account.budget.unmapFailed()
	}
}

func (account *MemoryAccount) charge() (charge uint64) {
	return max(account.reserved, account.used)
}
