package identity

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
)

const ActionIdentity = "git.identity"

func (i *localIdentities) Actions() map[string]route.ActionFunc {
	return map[string]route.ActionFunc{ActionIdentity: i.identity}
}

func (i *localIdentities) identity(
	call invocation.Call,
	_ string,
) (
	result answer.ActionResult,
	err error,
) {
	if err = guest.RequireFolder(call); err != nil {
		return answer.ActionResult{}, err
	}
	encoded, err := codec.EncodeJSON(i.Current(call.CWD))
	if err != nil {
		return answer.ActionResult{}, problem.Failed(err.Error())
	}
	return answer.ActionResult{Value: string(encoded)}, nil
}
