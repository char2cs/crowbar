package spawn

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/intake"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/retry"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/where"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/lineage"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/setup"
)

func (s *maker) NewThread(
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
		return s.brancher.NewBranch(call, values.Name)
	case where.Import:
		return s.onImport(call, values)
	}
	return answer.ActionResult{}, problem.Invalid("unknown destination " + string(values.Where))
}

func (s *maker) inWorktree(call invocation.Call) (
	result answer.ActionResult,
	err error,
) {
	owner, found, err := s.rows.OwnerAt(call.SpaceID, call.FolderKey)
	if err != nil {
		return answer.ActionResult{}, err
	}
	if !found || owner.Kind == lineage.KindPlaceholder {
		return answer.ActionResult{}, problem.Invalid("this row has no worktree")
	}
	return where.FolderResult(call.FolderKey)
}

func (s *maker) onImport(
	call invocation.Call,
	values where.Values,
) (
	result answer.ActionResult,
	err error,
) {
	if values.Remote == "" {
		return answer.ActionResult{}, problem.Invalid("pick a branch to import")
	}
	key, err := s.importer.Import(call, intake.ImportRequest{Branch: values.Remote, Lock: values.Lock})
	if err != nil {
		return answer.ActionResult{}, err
	}
	return where.FolderResult(key)
}

type maker struct {
	rows     setup.Rows
	importer intake.Importer
	retrier  retry.Retrier
	brancher Brancher
}

func New(
	rows setup.Rows,
	importer intake.Importer,
	retrier retry.Retrier,
	brancher Brancher,
) Creator {
	return &maker{rows: rows, importer: importer, retrier: retrier, brancher: brancher}
}
