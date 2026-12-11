package extension

import (
	"context"
	"errors"
	"fmt"
)

const installedFailure = "extension: safe mode: list installed: %w"

type safemodeDisabler struct {
	extension *Extension
}

func (d safemodeDisabler) DisableAll(
	ctx context.Context,
) error {
	ids, err := d.extension.unpacker.Installed()
	if err != nil {
		return fmt.Errorf(installedFailure, err)
	}
	var failures []error
	for _, id := range ids {
		failures = append(failures, d.extension.Disable(ctx, id))
	}
	return errors.Join(failures...)
}
