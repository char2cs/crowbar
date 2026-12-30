package hosting

import (
	"github.com/char2cs/crowbar/extensions/git/internal/hosting/port"
	"github.com/char2cs/crowbar/extensions/git/internal/hosting/record"
	"github.com/char2cs/crowbar/extensions/git/internal/hosting/request"
	"github.com/char2cs/crowbar/extensions/guest/problem"
	"github.com/char2cs/crowbar/extensions/guest/route"
)

const noNumber = "which one? Give its number"

func (h *hosting) reads(named map[string]route.ServeFunc) {
	named["list-pull-requests"] = answering(func(
		space string,
		asked request.Query,
	) (
		list record.List[record.PullRequest],
		err error,
	) {
		forge, err := h.forge(space, asked.Repository)
		if err != nil {
			return list, err
		}
		return forge.PullRequests(asked)
	})
	named["list-issues"] = answering(func(
		space string,
		asked request.Query,
	) (
		list record.List[record.Issue],
		err error,
	) {
		forge, err := h.forge(space, asked.Repository)
		if err != nil {
			return list, err
		}
		return forge.Issues(asked)
	})
	named["list-comments"] = answering(func(
		space string,
		asked request.Query,
	) (
		list record.List[record.Comment],
		err error,
	) {
		forge, err := h.forge(space, asked.Repository)
		if err != nil {
			return list, err
		}
		return forge.Comments(asked)
	})
	named["get-pull-request"] = answering(h.detail)
}

func (h *hosting) forge(
	space string,
	repository string,
) (
	forge port.Forge,
	err error,
) {
	found, err := h.deps.Finder.Named(space, repository)
	if err != nil {
		return nil, err
	}
	return Open(h.deps.Exec, found)
}

func (h *hosting) numbered(
	space string,
	repository string,
	number int,
) (
	forge port.Forge,
	err error,
) {
	if number <= 0 {
		return nil, problem.Invalid(noNumber)
	}
	return h.forge(space, repository)
}

func (h *hosting) detail(
	space string,
	asked request.Change,
) (
	detail record.Detail,
	err error,
) {
	forge, err := h.numbered(space, asked.Repository, asked.Number)
	if err != nil {
		return detail, err
	}
	return forge.Detail(asked.Number)
}
