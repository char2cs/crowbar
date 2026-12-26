package track

import "context"

type untracked func()

func Untracked() Delivery {
	return untracked(nil)
}

func (untracked) Submit(
	string,
	int64,
) {
}

func (untracked) Settle(
	context.Context,
	string,
	int64,
) {
}

func (untracked) Skip(
	context.Context,
	string,
	int64,
) {
}
