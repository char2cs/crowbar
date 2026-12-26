//go:build roundtrip

package sys

import (
	"context"
	"math"

	rtrandom "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/random"
)

type randomFake struct {
	bytes  []uint8
	number uint64
}

func NewRandom() rtrandom.Host {
	return randomFake{bytes: []uint8{1, 2, 3, 4}, number: math.MaxUint64}
}

func (r randomFake) GetRandomBytes(
	_ context.Context,
	_ uint64,
) (
	[]uint8,
	error,
) {
	return r.bytes, nil
}

func (r randomFake) GetRandomU64(
	_ context.Context,
) (
	uint64,
	error,
) {
	return r.number, nil
}
