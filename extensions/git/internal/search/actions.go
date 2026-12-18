package search

import (
	"errors"

	"github.com/char2cs/crowbar/extensions/git/internal/diff"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
)

const ActionSearch = "git.review-search"

type actions struct {
	reader *Reader
	refs   diff.Refs
}

func (r *Reader) Actions(refs diff.Refs) map[string]route.ActionFunc {
	routes := &actions{reader: r, refs: refs}
	return map[string]route.ActionFunc{ActionSearch: routes.search}
}

func (a *actions) search(
	call invocation.Call,
	values string,
) (
	result answer.ActionResult,
	err error,
) {
	var req request
	if err = guest.DecodeValues(call, values, &req); err != nil {
		return answer.ActionResult{}, err
	}
	ref, err := diff.Resolve(a.refs, call, req.Commit)
	if err != nil {
		return answer.ActionResult{}, guestError(err)
	}
	opts := Options{Regex: req.Regex, CaseSensitive: req.CaseSensitive, Limit: req.Limit}
	hits, truncated, err := a.reader.Search(call.CWD, ref, req.Query, opts)
	if err != nil {
		return answer.ActionResult{}, guestError(err)
	}
	encoded, err := codec.EncodeJSON(map[string]any{"hits": hits, "truncated": truncated})
	if err != nil {
		return answer.ActionResult{}, problem.Failed(err.Error())
	}
	return answer.ActionResult{Value: string(encoded)}, nil
}

func guestError(err error) error {
	var invalid InvalidError
	if errors.As(err, &invalid) {
		return problem.Invalid(err.Error())
	}
	return diff.GuestError(err)
}
