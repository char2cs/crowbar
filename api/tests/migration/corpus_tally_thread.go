package migration

import (
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/tree"
)

func tallyTrees(
	counts *CorpusCounts,
	world corpusWorld,
) {
	known := []tree.Kind{tree.KindFolder, tree.KindRepo, tree.KindWorkspace, tree.KindChat}
	for key, t := range world.trees {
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
	counts *CorpusCounts,
	t tree.Tree,
) {
	for _, p := range t.Chats {
		if hangsOffNothing(t, p.ParentID) {
			counts.Rehung++
		}
	}
}

func tallyNode(
	counts *CorpusCounts,
	t tree.Tree,
	n tree.Node,
	known []tree.Kind,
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
	counts *CorpusCounts,
	world corpusWorld,
) {
	status := map[string]domain.WorkspaceStatus{}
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
		if !placed || state == domain.WorkspaceStatusDeleted {
			counts.Skipped++
			continue
		}
		counts.Threads++
		counts.Placements++
		if chat.Surface == domain.SurfaceTerminal {
			counts.TerminalThreads++
		}
	}
}

type stagedMove struct {
	ledger.Move
	BranchOut bool `json:"branchOut"`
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
	rows []ledger.Row,
) (
	pending *stagedMove,
) {
	for _, row := range rows {
		if row.Kind != ledger.KindMove {
			continue
		}
		body, err := ledger.DecodeBody[stagedMove](row)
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
	if body.Phase == ledger.MoveRequested {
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
		case strings.Contains(file.path, "/prompts/"):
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
		if op.State == domain.OpFailed && !op.Dismissed {
			counts.FailedOperations++
			continue
		}
		counts.DroppedOperations++
	}
}
