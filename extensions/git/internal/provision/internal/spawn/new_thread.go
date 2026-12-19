package spawn

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/craft"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/intake"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/lineage"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/perform"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/retry"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/setup"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/where"
)

func (s *creator) NewThread(
	call invocation.Call,
	raw string,
) (
	result answer.ActionResult,
	err error,
) {
	if call.RetryOf != "" {
		return s.retrier.Retry(call, raw)
	}
	values, err := where.DecodeValues(raw)
	if err != nil {
		return answer.ActionResult{}, err
	}
	switch values.Where {
	case where.Worktree:
		return s.inWorktree(call)
	case where.NewBranch:
		return s.onNewBranch(call, values.Name)
	case where.Import:
		return s.onImport(call, values)
	}
	return answer.ActionResult{}, problem.Invalid("unknown destination " + string(values.Where))
}

func (s *creator) inWorktree(call invocation.Call) (
	result answer.ActionResult,
	err error,
) {
	owner, found := s.session.Owner(call.FolderKey)
	if !found || owner.Kind == lineage.KindPlaceholder {
		return answer.ActionResult{}, problem.Invalid("this row has no worktree")
	}
	return where.FolderResult(call.FolderKey)
}

func (s *creator) onImport(
	call invocation.Call,
	values where.Values,
) (
	result answer.ActionResult,
	err error,
) {
	if values.Remote == "" {
		return answer.ActionResult{}, problem.Invalid("pick a branch to import")
	}
	key, err := s.session.Deps.Importer.Import(call, intake.ImportRequest{Branch: values.Remote, Lock: values.Lock})
	if err != nil {
		return answer.ActionResult{}, err
	}
	return where.FolderResult(key)
}

type creator struct {
	session  *setup.Session
	executor perform.Executor
	retrier  retry.Retrier
	builder  craft.Builder
}

func New(
	session *setup.Session,
	executor perform.Executor,
	retrier retry.Retrier,
	builder craft.Builder,
) Creator {
	return &creator{session: session, executor: executor, retrier: retrier, builder: builder}
}
