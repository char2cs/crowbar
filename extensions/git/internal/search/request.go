package search

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

const (
	emptyValues   = "{}"
	invalidValues = "values are not valid for this action: %v"
	missingFolder = "call has no folder checkout"
)

type request struct {
	Commit        string `json:"commit"`
	Query         string `json:"query"`
	Regex         bool   `json:"regex"`
	CaseSensitive bool   `json:"caseSensitive"`
	Limit         int    `json:"limit"`
}

func decode(
	call guest.Call,
	values string,
) (
	req request,
	err error,
) {
	if call.CWD == "" {
		return request{}, guest.Invalid(missingFolder)
	}
	if strings.TrimSpace(values) == "" {
		values = emptyValues
	}
	if err = json.Unmarshal([]byte(values), &req); err != nil {
		return request{}, guest.Invalid(fmt.Sprintf(invalidValues, err))
	}
	return req, nil
}
