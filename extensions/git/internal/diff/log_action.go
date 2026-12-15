package diff

import "github.com/char2cs/crowbar/extensions/git/internal/guest"

func (a *actions) log(
	call guest.Call,
	values string,
) (
	result guest.ActionResult,
	err error,
) {
	var req request
	if err = guest.DecodeValues(call, values, &req); err != nil {
		return guest.ActionResult{}, err
	}
	return reply(a.reader.Log(call.CWD, req.Limit, req.Skip))
}
