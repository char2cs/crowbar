package codex

import (
	"fmt"
	"sync/atomic"
)

type Minter func() string

func Sequence(
	prefix string,
) Minter {
	var counter atomic.Int64
	return func() string {
		return fmt.Sprintf("%s-%04d", prefix, counter.Add(1))
	}
}
