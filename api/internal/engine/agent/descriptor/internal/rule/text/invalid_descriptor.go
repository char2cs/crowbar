package text

import (
	"errors"
	"fmt"
)

var ErrInvalidDescriptor = errors.New("agents: invalid descriptor")

func Invalid(
	id string,
	format string,
	args ...any,
) error {
	return fmt.Errorf("%w %q: %s", ErrInvalidDescriptor, id, fmt.Sprintf(format, args...))
}
