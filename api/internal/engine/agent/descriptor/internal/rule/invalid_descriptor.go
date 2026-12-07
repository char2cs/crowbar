package rule

import (
	"errors"
	"fmt"
)

var ErrInvalidDescriptor = errors.New("agents: invalid descriptor")

func invalid(
	id string,
	format string,
	args ...any,
) error {
	return fmt.Errorf("%w %q: %s", ErrInvalidDescriptor, id, fmt.Sprintf(format, args...))
}
