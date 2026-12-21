package instance

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/crash"
)

const (
	missingArgument = "%w: argument %d is missing"
	wrongArgument   = "%w: argument %d is %T, want %T"
	extraArguments  = "%w: %d arguments given, %d used"
)

type instanceArgs struct {
	args     []any
	position int
	err      error
}

func newInstanceArgs(args []any) *instanceArgs {
	return &instanceArgs{args: args}
}

func take[T any](reader *instanceArgs) (value T) {
	if reader.err != nil {
		return value
	}
	index := reader.position
	reader.position++
	if index >= len(reader.args) {
		reader.err = fmt.Errorf(missingArgument, crash.ErrArgument, index)
		return value
	}
	value, matches := reader.args[index].(T)
	if !matches {
		reader.err = fmt.Errorf(wrongArgument, crash.ErrArgument, index, reader.args[index], value)
	}
	return value
}

func (reader *instanceArgs) finish() (err error) {
	if reader.err != nil {
		return reader.err
	}
	if reader.position != len(reader.args) {
		return fmt.Errorf(extraArguments, crash.ErrArgument, len(reader.args), reader.position)
	}
	return nil
}
