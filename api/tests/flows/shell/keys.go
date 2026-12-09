package shell

import (
	"context"
	"errors"
	"fmt"
	"time"
)

const (
	opKeys            = "keys"
	opType            = "type"
	fieldKey          = "chord"
	fieldText         = "text"
	noTypingTargetMsg = "no page is ready to take typed text"
)

type Keys struct {
	driver caller
	poll   time.Duration
	wait   time.Duration
}

func NewKeys(
	driver caller,
	poll time.Duration,
	wait time.Duration,
) Keys {
	return Keys{driver: driver, poll: poll, wait: wait}
}

func (k Keys) Key(
	ctx context.Context,
	chord string,
) error {
	if _, err := k.driver.Call(ctx, opKeys, map[string]any{fieldKey: chord}); err != nil {
		return fmt.Errorf("key %q: %w", chord, err)
	}
	return nil
}

func (k Keys) Type(
	ctx context.Context,
	text string,
) error {
	ctx, cancel := context.WithTimeout(ctx, k.wait)
	defer cancel()
	ticker := time.NewTicker(k.poll)
	defer ticker.Stop()
	for {
		_, err := k.driver.Call(ctx, opType, map[string]any{fieldText: text})
		if !awaitsTarget(err) {
			return typed(text, err)
		}
		select {
		case <-ctx.Done():
			return typed(text, errors.Join(err, context.Cause(ctx)))
		case <-ticker.C:
		}
	}
}

func awaitsTarget(
	err error,
) bool {
	var refused *RefusedError
	return errors.As(err, &refused) && refused.Message == noTypingTargetMsg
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
