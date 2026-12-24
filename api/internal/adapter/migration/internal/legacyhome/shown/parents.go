package shown

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree"
)

func (s sidebar) placeBranches() {
	places := map[string]tree.Placement{}
	for id := range s.workspaces {
		if _, placed := s.nodes[id]; placed && s.branch(id) {
			places[id] = s.branchPlace(id)
		}
	}
	for id, place := range places {
		s.nodes[id].ParentID, s.nodes[id].Order = place.ParentID, place.Order
		s.hang(id, place.ParentID)
	}
}

func (s sidebar) branchPlace(
	id string,
) (
	place tree.Placement,
) {
	w := s.workspaces[id]
	place = s.filedAt(w)
	fork := s.forkOf(w)
	folder := place.ParentID
	if owned, owns := s.owned[folder]; owns {
		folder = owned
	}
	if fork == "" && folder != "" && !s.known(folder) {
		return place
	}
	if folder != id && s.holds(w.RepositoryID, folder) && (fork == "" || s.anchor(w.RepositoryID, place.ParentID) == fork) {
		place.ParentID = folder
		return place
	}
	place.ParentID = fork
	if fork == "" {
		place.ParentID = w.RepositoryID
	}
	return place
}

func (s sidebar) filedAt(
	w legacy.Workspace,
) (
	place tree.Placement,
) {
	node := s.nodes[w.ID]
	place = tree.Placement{ParentID: node.ParentID, Order: node.Order}
	if w.Status == legacy.StatusLocked {
		return place
	}
	for chat, workspace := range s.owned {
		if owner, known := s.chats[chat]; known && workspace == w.ID && s.records[chat].IsWorkspaceOwner && s.filed(owner, w.ID) {
			return owner.Placement
		}
	}
	return place
}

func (s sidebar) filed(
	chat *tree.Chat,
	own string,
) bool {
	_, placed := s.nodes[chat.ID]
	at := chat.Placement.ParentID
	return at != own && (placed || at != "")
}

func (s sidebar) forkOf(
	w legacy.Workspace,
) (
	fork string,
) {
	if s.branch(w.ParentID) && s.workspaces[w.ParentID].RepositoryID == w.RepositoryID {
		return w.ParentID
	}
	return ""
}

func (s sidebar) foldFolders() {
	held := map[string]string{}
	for id := range s.folders {
		n, placed := s.nodes[id]
		if !placed {
			continue
		}
		if _, chat := s.chats[n.ParentID]; chat {
			held[id] = s.container(n.ParentID)
			s.hang(id, n.ParentID)
		}
	}
	for id, parent := range held {
		s.nodes[id].ParentID = parent
	}
}

func (s sidebar) liftThreads() {
	for _, c := range s.chats {
		if workspace, owns := s.owned[c.Placement.ParentID]; owns {
			c.Placement.ParentID = workspace
		}
	}
}

func (s sidebar) hang(
	row string,
	thread string,
) {
	if _, chat := s.chats[thread]; !chat || s.ownsRow(thread) {
		return
	}
	seen := []string{}
	for !slices.Contains(seen, thread) {
		seen = append(seen, thread)
		above := s.chats[thread].Placement.ParentID
		if _, chat := s.chats[above]; !chat || s.ownsRow(above) {
			break
		}
		thread = above
	}
	s.hung[row] = thread
}
