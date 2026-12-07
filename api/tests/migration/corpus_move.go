package migration

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

func (b *corpusBuilder) requestBranchOut(
	chat domain.Chat,
	from domain.Workspace,
	branch string,
) {
	body := fmt.Sprintf(
		`{"phase":%q,"requestId":%q,"branchOut":true,"branch":%q,"base":%q,"from":%q,"fromDir":%q,"repo":%q}`,
		ledger.MoveRequested, b.id("request"), branch, b.id("commit"), from.ID, from.WorktreePath, from.RepoID,
	)
	b.row(chat.ID, ledger.KindMove, "", body)
}

func (b *corpusBuilder) requestMove(
	chat domain.Chat,
	from domain.Workspace,
	to domain.Workspace,
) {
	body := fmt.Sprintf(
		`{"phase":%q,"requestId":%q,"to":%q,"from":%q,"fromDir":%q,"by":"user"}`,
		ledger.MoveRequested, b.id("request"), to.ID, from.ID, from.WorktreePath,
	)
	b.row(chat.ID, ledger.KindMove, "", body)
}

func (b *corpusBuilder) completeMove(
	chat domain.Chat,
	from domain.Workspace,
	to domain.Workspace,
) {
	request := b.id("request")
	requested := fmt.Sprintf(`{"phase":%q,"requestId":%q,"to":%q,"from":%q,"fromDir":%q}`,
		ledger.MoveRequested, request, to.ID, from.ID, from.WorktreePath)
	done := fmt.Sprintf(`{"phase":%q,"requestId":%q,"to":%q,"from":%q,"fromDir":%q,"toDir":%q}`,
		ledger.MoveDone, request, to.ID, from.ID, from.WorktreePath, to.WorktreePath)
	b.row(chat.ID, ledger.KindMove, "", requested)
	b.row(chat.ID, ledger.KindMove, "", done)
}
