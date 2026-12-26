package memory

import (
	"math"
	"sync"

	"golang.org/x/sys/unix"
)

const minimumMapping = 1 << 16

type linear struct {
	mu      sync.Mutex
	account *lease
	reserve uint64
	region  []byte
	size    uint64
}

func (memory *linear) Reallocate(size uint64) (buffer []byte) {
	memory.mu.Lock()
	defer memory.mu.Unlock()
	if size > memory.reserve {
		return nil
	}
	if !memory.account.resize(memory.size, size) {
		return nil
	}
	if memory.region == nil && !memory.mapRegion() {
		memory.account.resize(size, memory.size)
		return nil
	}
	memory.size = size
	return memory.region[:size]
}

func (memory *linear) Free() {
	memory.mu.Lock()
	defer memory.mu.Unlock()
	if memory.region != nil {
		memory.account.retire(memory.region)
		memory.region = nil
	}
	memory.account.resize(memory.size, 0)
	memory.size = 0
}

func (memory *linear) mapRegion() (mapped bool) {
	if memory.reserve > math.MaxInt32 {
		return false
	}
	length := max(int(memory.reserve), minimumMapping)
	region, err := unix.Mmap(
		-1,
		0,
		length,
		unix.PROT_READ|unix.PROT_WRITE,
		unix.MAP_ANON|unix.MAP_PRIVATE,
	)
	if err != nil {
		return false
	}
	memory.region = region
	return true
}
