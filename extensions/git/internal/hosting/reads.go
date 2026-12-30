package hosting

import (
	"github.com/char2cs/crowbar/extensions/git/internal/hosting/port"
	"github.com/char2cs/crowbar/extensions/git/internal/hosting/record"
	"github.com/char2cs/crowbar/extensions/git/internal/hosting/request"
	"github.com/char2cs/crowbar/extensions/guest/problem"
	"github.com/char2cs/crowbar/extensions/guest/route"
)

const (
	noNumber  = "which one? Give its number"
	mostItems = 1000
	tooMany   = "There are more than 1000. Narrow it by state or labels."
)

func (h *hosting) reads(named map[string]route.ServeFunc) {
	named["list-pull-requests"] = answering(h.pullRequests)
	named["list-issues"] = answering(h.issues)
	named["list-comments"] = answering(h.comments)
	named["get-pull-request"] = answering(h.detail)
}

func every[T any](
	list record.List[T],
	err error,
) (
	items []T,
	failure error,
) {
	if err != nil {
		return nil, err
	}
	cut := !list.Complete || len(list.Items) > mostItems
	if cut {
		return nil, problem.Invalid(tooMany)
	}
	return list.Items, nil
}

func (h *hosting) pullRequests(
	space string,
	asked request.Query,
) (
	pulls []record.PullRequest,
	err error,
) {
	forge, err := h.forge(space, asked.Repository)
	if err != nil {
		return nil, err
	}
	return every(forge.PullRequests(asked))
}

func (h *hosting) issues(
	space string,
	asked request.Query,
) (
	issues []record.Issue,
	err error,
) {
	forge, err := h.forge(space, asked.Repository)
	if err != nil {
		return nil, err
	}
	return every(forge.Issues(asked))
}

func (h *hosting) comments(
	space string,
	asked request.Query,
) (
	comments []record.Comment,
	err error,
) {
	forge, err := h.forge(space, asked.Repository)
	if err != nil {
		return nil, err
	}
	return every(forge.Comments(asked))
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
