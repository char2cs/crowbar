package shell

import (
	"context"
	"fmt"
)

const (
	opKeys    = "keys"
	opType    = "type"
	fieldKey  = "chord"
	fieldText = "text"
)

type Keys struct {
	driver caller
}

func NewKeys(
	driver caller,
) Keys {
	return Keys{driver: driver}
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
	if _, err := k.driver.Call(ctx, opType, map[string]any{fieldText: text}); err != nil {
		return fmt.Errorf("type %q: %w", text, err)
	}
	return nil
}
