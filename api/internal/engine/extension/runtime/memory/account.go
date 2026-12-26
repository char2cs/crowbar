package memory

import "github.com/tetratelabs/wazero/experimental"

type Account interface {
	Allocate(
		capacity uint64,
		maximum uint64,
	) (
		memory experimental.LinearMemory,
	)
	Used() (used uint64)
	Close()
}
