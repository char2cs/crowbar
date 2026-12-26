package input

import (
	"context"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/wire"
)

const (
	opKeys            = "keys"
	opType            = "type"
	fieldKey          = "chord"
	fieldText         = "text"
	noTypingTargetMsg = "no page is ready to take typed text"
)

type Keys struct {
	driver wire.Caller
	poll   time.Duration
	wait   time.Duration
}

func NewKeys(
	driver wire.Caller,
	poll time.Duration,
	wait time.Duration,
) Keys {
	return Keys{driver: driver, poll: poll, wait: wait}
}

func (k Keys) Key(
	ctx context.Context,
	chord string,
) error {
	send := func(ctx context.Context) error {
		_, err := k.driver.Call(ctx, opKeys, map[string]any{fieldKey: chord})
		return err
	}
	if err := awaiting(ctx, wire.Patience{Poll: k.poll, Wait: k.wait}, awaitsTarget, send); err != nil {
		return fmt.Errorf("key %q: %w", chord, err)
	}
	return nil
}

func (k Keys) Type(
	ctx context.Context,
	text string,
) error {
	send := func(ctx context.Context) error {
		_, err := k.driver.Call(ctx, opType, map[string]any{fieldText: text})
		return err
	}
	return typed(text, awaiting(ctx, wire.Patience{Poll: k.poll, Wait: k.wait}, awaitsTarget, send))
}

func typed(
	text string,
	err error,
) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("type %q: %w", text, err)
}
