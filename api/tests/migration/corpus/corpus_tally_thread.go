package corpus

import (
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/internal/draft"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/plan"

	"github.com/char2cs/crowbar/api/tests/migration/legacy"
	"github.com/char2cs/crowbar/api/tests/migration/legacy/operation"
	"github.com/char2cs/crowbar/api/tests/migration/legacy/thread"
	"github.com/char2cs/crowbar/api/tests/migration/legacy/tree"

	ledgermove "github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

func tallyTrees(
	counts *plan.Counts,
	world draft.World,
) {
	known := []tree.NodeKind{tree.KindFolder, tree.KindRepo, tree.KindWorkspace, tree.KindChat}
	for key, t := range world.Trees {
		counts.UserFolders += len(t.Folders)
		if key == tree.Unplaced {
			counts.DroppedOrphans += len(t.Nodes)
			counts.Unplaced += len(t.Chats)
			continue
		}
		for _, n := range t.Nodes {
			tallyNode(counts, t, n, known)
		}
		tallyPlacements(counts, t)
	}
}

func tallyPlacements(
	counts *plan.Counts,
	t tree.Tree,
) {
	for _, p := range t.Chats {
		if hangsOffNothing(t, p.ParentID) {
			counts.Rehung++
		}
	}
}

func tallyNode(
	counts *plan.Counts,
	t tree.Tree,
	n tree.Node,
	known []tree.NodeKind,
) {
	if !slices.Contains(known, n.Kind) {
		counts.UnknownShapes++
	}
	if hangsOffNothing(t, n.ParentID) {
		counts.Rehung++
	}
	_, underChat := t.Chats[n.ParentID]
	if underChat && n.Kind == tree.KindWorkspace {
		counts.Flattened++
	}
}

func hangsOffNothing(
	t tree.Tree,
	parent string,
) bool {
	_, node := t.Nodes[parent]
	_, chat := t.Chats[parent]
	return parent != "" && !node && !chat
}

func tallyThreads(
	counts *plan.Counts,
	world draft.World,
) {
	status := map[string]string{}
	for _, ws := range world.Workspaces {
		status[ws.ID] = ws.Status
	}
	chatIDs := map[string]bool{}
	for _, chat := range world.Chats {
		chatIDs[chat.ID] = true
	}
	for _, chat := range world.Chats {
		if chatIDs[chat.ParentID] {
			counts.NestedChats++
		}
		state, placed := status[chat.WorkspaceID]
		if !placed || state == legacy.StatusDeleted {
			counts.Skipped++
			continue
		}
		counts.Threads++
		counts.Placements++
		if chat.Surface == thread.SurfaceTerminal {
			counts.TerminalThreads++
		}
	}
}

func tallyMoves(
	counts *plan.Counts,
	world draft.World,
) {
	for _, rows := range world.Ledger {
		pending := pendingMove(rows)
		if pending == nil {
			continue
		}
		if pending.BranchOut {
			counts.PendingBranchOuts++
			continue
		}
		counts.PendingMoves++
	}
}

func pendingMove(
	rows []ledgerrow.Row,
) (
	pending *stagedMove,
) {
	for _, row := range rows {
		if row.Kind != ledgerrow.KindMove {
			continue
		}
		body, err := ledgerrow.DecodeBody[stagedMove](row)
		if err != nil {
			continue
		}
		pending = nextPending(pending, body)
	}
	return pending
}

func nextPending(
	pending *stagedMove,
	body stagedMove,
) *stagedMove {
	if body.Phase == ledgermove.Requested {
		return &body
	}
	if pending != nil && pending.RequestID == body.RequestID {
		return nil
	}
	return pending
}

func tallyFiles(
	counts *plan.Counts,
	world draft.World,
) {
	for _, file := range world.Files {
		switch {
		case strings.Contains(file.Path, "/attachments/"):
			counts.Attachments++
		case strings.Contains(file.Path, "/relay/"):
			counts.RelayFiles++
		case strings.Contains(file.Path, "/prompt-requests/"):
			counts.PromptFiles++
		case strings.HasSuffix(file.Path, ".buf"):
			counts.TerminalBuffers++
		}
	}
}

func tallyOperations(
	counts *plan.Counts,
	world draft.World,
) {
	for _, op := range world.Operations {
		if op.State == operation.Failed && !op.Dismissed {
			counts.FailedOperations++
			continue
		}
		counts.DroppedOperations++
	}
}
