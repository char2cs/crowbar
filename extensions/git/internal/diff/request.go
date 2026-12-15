package diff

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

const (
	emptyValues    = "{}"
	invalidValues  = "values are not valid for this action: %v"
	missingFolder  = "call has no folder checkout"
	viewFiles      = "files"
	viewOutline    = "outline"
	viewPatch      = "patch"
	viewSides      = "sides"
	unknownViewFmt = "unknown view: %s"
)

type request struct {
	Commit   string `json:"commit"`
	View     string `json:"view"`
	Path     string `json:"path"`
	OldPath  string `json:"oldPath"`
	MaxLines int    `json:"maxLines"`
	Limit    int    `json:"limit"`
	Skip     int    `json:"skip"`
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
