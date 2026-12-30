package guest

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/extensions/guest/codec"
	"github.com/char2cs/crowbar/extensions/guest/invocation"
	"github.com/char2cs/crowbar/extensions/guest/problem"
)

const (
	emptyValues   = "{}"
	invalidValues = "values are not valid for this action: %v"
	missingFolder = "call has no folder checkout"
)

func RequireFolder(call invocation.Call) error {
	if call.CWD == "" {
		return problem.Invalid(missingFolder)
	}
	return nil
}

func DecodeValues(
	call invocation.Call,
	values string,
	target any,
) error {
	if err := RequireFolder(call); err != nil {
		return err
	}
	if strings.TrimSpace(values) == "" {
		values = emptyValues
	}
	if err := codec.DecodeJSON([]byte(values), target); err != nil {
		return problem.Invalid(fmt.Sprintf(invalidValues, err))
	}
	return nil
}
