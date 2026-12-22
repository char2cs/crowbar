package migration

import (
	"fmt"

	ledgermove "github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

func requestBranchOut(
	b *corpusBuilder,
	chat legacyChatRecord,
	from legacyWorkspace,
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
	chat legacyChatRecord,
	from legacyWorkspace,
	to legacyWorkspace,
) {
	body := fmt.Sprintf(
		`{"phase":%q,"requestId":%q,"to":%q,"from":%q,"fromDir":%q,"by":"user"}`,
		ledgermove.Requested, b.id("request"), to.ID, from.ID, from.WorktreePath,
	)
	b.row(chat.ID, ledgerrow.KindMove, "", body)
}

func completeMove(
	b *corpusBuilder,
	chat legacyChatRecord,
	from legacyWorkspace,
	to legacyWorkspace,
) {
	request := b.id("request")
	requested := fmt.Sprintf(`{"phase":%q,"requestId":%q,"to":%q,"from":%q,"fromDir":%q}`,
		ledgermove.Requested, request, to.ID, from.ID, from.WorktreePath)
	done := fmt.Sprintf(`{"phase":%q,"requestId":%q,"to":%q,"from":%q,"fromDir":%q,"toDir":%q}`,
		ledgermove.Done, request, to.ID, from.ID, from.WorktreePath, to.WorktreePath)
	b.row(chat.ID, ledgerrow.KindMove, "", requested)
	b.row(chat.ID, ledgerrow.KindMove, "", done)
}
