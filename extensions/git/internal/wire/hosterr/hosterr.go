package hosterr

import (
	"errors"
	"fmt"
	"io/fs"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

func Missing(err error) error {
	var failure guest.Error
	if errors.As(err, &failure) && failure.Kind == guest.KindNotFound {
		return fmt.Errorf("%w: %w", fs.ErrNotExist, err)
	}
	return err
}

func Denial(err error) (
	reason string,
	denied bool,
) {
	var failure guest.Error
	if !errors.As(err, &failure) {
		return "", false
	}
	denied = failure.Kind == guest.KindRefused || failure.Kind == guest.KindNeedsApproval
	return failure.Message, denied
}
