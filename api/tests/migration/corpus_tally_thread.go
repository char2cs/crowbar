package migration

import (
	"slices"
	"strings"

	ledgermove "github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

func tallyTrees(
	counts *CorpusCounts,
	world corpusWorld,
) {
	known := []legacyNodeKind{legacyNodeKindFolder, legacyNodeKindRepo, legacyNodeKindWorkspace, legacyNodeKindChat}
	for key, t := range world.trees {
		counts.UserFolders += len(t.Folders)
		if key == legacyUnplaced {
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
	counts *CorpusCounts,
	t legacyTree,
) {
	for _, p := range t.Chats {
		if hangsOffNothing(t, p.ParentID) {
			counts.Rehung++
		}
	}
}

func tallyNode(
	counts *CorpusCounts,
	t legacyTree,
	n legacyNode,
	known []legacyNodeKind,
) {
	if !slices.Contains(known, n.Kind) {
		counts.UnknownShapes++
	}
	if hangsOffNothing(t, n.ParentID) {
		counts.Rehung++
	}
	_, underChat := t.Chats[n.ParentID]
	if underChat && n.Kind == legacyNodeKindWorkspace {
		counts.Flattened++
	}
}

func hangsOffNothing(
	t legacyTree,
	parent string,
) bool {
	_, node := t.Nodes[parent]
	_, chat := t.Chats[parent]
	return parent != "" && !node && !chat
}

func tallyThreads(
	counts *CorpusCounts,
	world corpusWorld,
) {
	status := map[string]string{}
	for _, ws := range world.workspaces {
		status[ws.ID] = ws.Status
	}
	chatIDs := map[string]bool{}
	for _, chat := range world.chats {
		chatIDs[chat.ID] = true
	}
	for _, chat := range world.chats {
		if chatIDs[chat.ParentID] {
			counts.NestedChats++
		}
		state, placed := status[chat.WorkspaceID]
		if !placed || state == legacyStatusDeleted {
			counts.Skipped++
			continue
		}
		counts.Threads++
		counts.Placements++
		if chat.Surface == legacySurfaceTerminal {
			counts.TerminalThreads++
		}
	}
}

func tallyMoves(
	counts *CorpusCounts,
	world corpusWorld,
) {
	for _, rows := range world.ledger {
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
	counts *CorpusCounts,
	world corpusWorld,
) {
	for _, file := range world.files {
		switch {
		case strings.Contains(file.path, "/attachments/"):
			counts.Attachments++
		case strings.Contains(file.path, "/relay/"):
			counts.RelayFiles++
		case strings.Contains(file.path, "/prompt-requests/"):
			counts.PromptFiles++
		case strings.HasSuffix(file.path, ".buf"):
			counts.TerminalBuffers++
		}
	}
}

func tallyOperations(
	counts *CorpusCounts,
	world corpusWorld,
) {
	for _, op := range world.operations {
		if op.State == legacyOpFailed && !op.Dismissed {
			counts.FailedOperations++
			continue
		}
		counts.DroppedOperations++
	}
}
