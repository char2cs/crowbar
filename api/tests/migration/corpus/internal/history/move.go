package history

import (
	"fmt"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/internal/draft"

	"github.com/char2cs/crowbar/api/tests/migration/legacy"
	"github.com/char2cs/crowbar/api/tests/migration/legacy/thread"

	ledgermove "github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

func RequestBranchOut(
	b *draft.Builder,
	chat thread.ChatRecord,
	from legacy.Workspace,
	branch string,
) {
	body := fmt.Sprintf(
		`{"phase":%q,"requestId":%q,"branchOut":true,"branch":%q,"base":%q,"from":%q,"fromDir":%q,"repo":%q}`,
		ledgermove.Requested, b.ID("request"), branch, b.ID("commit"), from.ID, from.WorktreePath, from.RepoID,
	)
	b.Row(chat.ID, ledgerrow.KindMove, "", body)
}

func RequestMove(
	b *draft.Builder,
	chat thread.ChatRecord,
	from legacy.Workspace,
	to legacy.Workspace,
) {
	body := fmt.Sprintf(
		`{"phase":%q,"requestId":%q,"to":%q,"from":%q,"fromDir":%q,"by":"user"}`,
		ledgermove.Requested, b.ID("request"), to.ID, from.ID, from.WorktreePath,
	)
	b.Row(chat.ID, ledgerrow.KindMove, "", body)
}

func CompleteMove(
	b *draft.Builder,
	chat thread.ChatRecord,
	from legacy.Workspace,
	to legacy.Workspace,
) {
	request := b.ID("request")
	requested := fmt.Sprintf(`{"phase":%q,"requestId":%q,"to":%q,"from":%q,"fromDir":%q}`,
		ledgermove.Requested, request, to.ID, from.ID, from.WorktreePath)
	done := fmt.Sprintf(`{"phase":%q,"requestId":%q,"to":%q,"from":%q,"fromDir":%q,"toDir":%q}`,
		ledgermove.Done, request, to.ID, from.ID, from.WorktreePath, to.WorktreePath)
	b.Row(chat.ID, ledgerrow.KindMove, "", requested)
	b.Row(chat.ID, ledgerrow.KindMove, "", done)
}
