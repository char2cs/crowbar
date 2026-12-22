package perform_test

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/preview"
	"github.com/char2cs/crowbar/extensions/git/tests/provisionrig"
)

func newThread(
	r *provisionrig.Rig,
	call invocation.Call,
) (
	result answer.ActionResult,
	err error,
) {
	return r.Service.Actions()[preview.SubmitAction](call, provisionrig.NewBranchValues)
}
