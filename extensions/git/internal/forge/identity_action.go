package forge

import (
	"encoding/json"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

const ActionIdentity = "git.identity"

func (i *Identities) Actions() map[string]guest.ActionFunc {
	return map[string]guest.ActionFunc{ActionIdentity: i.identity}
}

func (i *Identities) identity(
	call guest.Call,
	_ string,
) (
	result guest.ActionResult,
	err error,
) {
	if err = guest.RequireFolder(call); err != nil {
		return guest.ActionResult{}, err
	}
	encoded, err := json.Marshal(i.Current(call.CWD))
	if err != nil {
		return guest.ActionResult{}, guest.Failed(err.Error())
	}
	return guest.ActionResult{Value: string(encoded)}, nil
}
