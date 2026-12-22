package migration

import (
	"fmt"

	"github.com/char2cs/crowbar/api/tests/migration/legacy"
	"github.com/char2cs/crowbar/api/tests/migration/legacy/thread"

	ledgermove "github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

func requestBranchOut(
	b *corpusBuilder,
	chat thread.ChatRecord,
	from legacy.Workspace,
	branch string,
) {
	body := fmt.Sprintf(
		`{"phase":%q,"requestId":%q,"branchOut":true,"branch":%q,"base":%q,"from":%q,"fromDir":%q,"repo":%q}`,
		ledgermove.Requested, b.id("request"), branch, b.id("commit"), from.ID, from.WorktreePath, from.RepoID,
	)
	b.row(chat.ID, ledgerrow.KindMove, "", body)
}

func requestMove(
	b *corpusBuilder,
	chat thread.ChatRecord,
	from legacy.Workspace,
	to legacy.Workspace,
) {
	body := fmt.Sprintf(
		`{"phase":%q,"requestId":%q,"to":%q,"from":%q,"fromDir":%q,"by":"user"}`,
		ledgermove.Requested, b.id("request"), to.ID, from.ID, from.WorktreePath,
	)
	b.row(chat.ID, ledgerrow.KindMove, "", body)
}

func completeMove(
	b *corpusBuilder,
	chat thread.ChatRecord,
	from legacy.Workspace,
	to legacy.Workspace,
) {
	request := b.id("request")
	requested := fmt.Sprintf(`{"phase":%q,"requestId":%q,"to":%q,"from":%q,"fromDir":%q}`,
		ledgermove.Requested, request, to.ID, from.ID, from.WorktreePath)
	done := fmt.Sprintf(`{"phase":%q,"requestId":%q,"to":%q,"from":%q,"fromDir":%q,"toDir":%q}`,
		ledgermove.Done, request, to.ID, from.ID, from.WorktreePath, to.WorktreePath)
	b.row(chat.ID, ledgerrow.KindMove, "", requested)
	b.row(chat.ID, ledgerrow.KindMove, "", done)
}
