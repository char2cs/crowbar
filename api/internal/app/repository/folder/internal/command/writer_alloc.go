package command

import (
	"context"
	"fmt"
)

func (w *Writer) Allocate(
	ctx context.Context,
	space string,
	extension string,
	hint string,
	key string,
) (
	path string,
	err error,
) {
	evt, err := w.send(ctx, AllocPath{Home: w.home, Space: space, Extension: extension, Hint: hint, Key: key})
	if err != nil {
		return "", err
	}
	allocations := evt.Aggregate.Allocations
	if len(allocations) == 0 {
		return "", fmt.Errorf("folder: allocate %q: %w", hint, ErrAllocationScope)
	}
	return allocations[len(allocations)-1].Path, nil
}

func (w *Writer) RegisterAllocation(
	ctx context.Context,
	space string,
	extension string,
	path string,
) error {
	_, err := w.send(ctx, AllocRegister{Space: space, Extension: extension, Path: path})
	return err
}
