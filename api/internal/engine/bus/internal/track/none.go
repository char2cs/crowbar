package track

import "context"

type None struct{}

func (None) Submit(string, int64) {}

func (None) Settle(context.Context, string, int64) {}

func (None) Skip(context.Context, string, int64) {}
