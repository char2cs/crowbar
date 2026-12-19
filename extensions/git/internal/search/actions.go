package search

import (
	"errors"

	"github.com/char2cs/crowbar/extensions/git/internal/diff/arg"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/search/internal/hunk"
)

const ActionSearch = "git.review-search"

type actions struct {
	reader *Reader
	refs   arg.Refs
}

func (r *Reader) Actions(refs arg.Refs) map[string]guest.ActionFunc {
	routes := &actions{reader: r, refs: refs}
	return map[string]guest.ActionFunc{ActionSearch: routes.search}
}

func (a *actions) search(
	call guest.Call,
	values string,
) (
	result guest.ActionResult,
	err error,
) {
	var req hunk.Request
	if err = guest.DecodeValues(call, values, &req); err != nil {
		return guest.ActionResult{}, err
	}
	ref, err := arg.Resolve(a.refs, call, req.Commit)
	if err != nil {
		return guest.ActionResult{}, guestError(err)
	}
	opts := hunk.Options{Regex: req.Regex, CaseSensitive: req.CaseSensitive, Limit: req.Limit}
	hits, truncated, err := a.reader.Search(call.CWD, ref, req.Query, opts)
	if err != nil {
		return guest.ActionResult{}, guestError(err)
	}
	encoded, err := guest.EncodeJSON(map[string]any{"hits": hits, "truncated": truncated})
	if err != nil {
		return guest.ActionResult{}, guest.Failed(err.Error())
	}
	return guest.ActionResult{Value: string(encoded)}, nil
}

func guestError(err error) error {
	var invalid InvalidError
	if errors.As(err, &invalid) {
		return guest.Invalid(err.Error())
	}
	return arg.GuestError(err)
}
