package waitfix

import (
	"context"
)

type FakeSweep struct {
	Open       []string
	Compacting []string
	Err        error
}

func (s FakeSweep) OpenChats(
	_ context.Context,
) (
	[]string,
	error,
) {
	return s.Open, s.Err
}

func (s FakeSweep) CompactingChats(
	_ context.Context,
) (
	[]string,
	error,
) {
	return s.Compacting, s.Err
}

func (s FakeSweep) Forget(
	_ context.Context,
	_ string,
) error {
	return nil
}
