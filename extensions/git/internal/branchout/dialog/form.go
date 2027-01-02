package dialog

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

type Form struct {
	Name       string `json:"name"`
	Repository string `json:"repository"`
}

func DecodeForm(raw string) (
	form Form,
	err error,
) {
	if err = codec.DecodeJSON([]byte(raw), &form); err != nil {
		return Form{}, problem.Invalid(fmt.Sprintf("move to branch: %v", err))
	}
	form.Name = strings.TrimSpace(form.Name)
	return form, nil
}
