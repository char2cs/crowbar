package guest

import (
	"encoding/json"
	"fmt"
	"strings"
)

const (
	emptyValues   = "{}"
	invalidValues = "values are not valid for this action: %v"
	missingFolder = "call has no folder checkout"
)

func RequireFolder(call Call) error {
	if call.CWD == "" {
		return Invalid(missingFolder)
	}
	return nil
}

func DecodeValues(
	call Call,
	values string,
	target any,
) error {
	if err := RequireFolder(call); err != nil {
		return err
	}
	if strings.TrimSpace(values) == "" {
		values = emptyValues
	}
	if err := json.Unmarshal([]byte(values), target); err != nil {
		return Invalid(fmt.Sprintf(invalidValues, err))
	}
	return nil
}
