package shown

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot"
)

type sidebar struct {
	nodes       map[string]*tree.Node
	chats       map[string]*tree.Chat
	folders     map[string]tree.Folder
	workspaces  map[string]legacy.Workspace
	repos       map[string]legacy.Repository
	records     map[string]legacy.ChatRecord
	homes       map[string]string
	owned       map[string]string
	checkouts   map[string]legacy.Workspace
	listedAfter map[string]string
	children    map[string][]string
}

func Arrange(
	facts *snapshot.Home,
	records []legacy.ChatRecord,
	owned map[string]string,
) {
	placeUnmoved(facts)
	s := index(facts, records, owned)
	s.cutLoops()
	s.adoptCheckouts()
	s.settle()
	s.placeWorkspaces()
	s.foldFolders()
	s.liftThreads()
	s.rank()
}

func placeUnmoved(
	facts *snapshot.Home,
) {
	placed := map[string]bool{}
	for _, n := range facts.Nodes {
		placed[n.ID] = true
	}
	for _, r := range facts.Repos {
		if !placed[r.ID] {
			facts.Nodes = append(facts.Nodes, tree.Node{ID: r.ID, Kind: tree.KindRepo})
		}
	}
	for _, f := range facts.Folders {
		if !placed[f.ID] {
			facts.Nodes = append(facts.Nodes, tree.Node{ID: f.ID, Kind: tree.KindFolder, ParentID: f.RepositoryID})
		}
	}
}

func index(
	facts *snapshot.Home,
	records []legacy.ChatRecord,
	owned map[string]string,
) (
	s sidebar,
) {
	s = sidebar{
		nodes:       map[string]*tree.Node{},
		chats:       map[string]*tree.Chat{},
		folders:     map[string]tree.Folder{},
		workspaces:  map[string]legacy.Workspace{},
		repos:       map[string]legacy.Repository{},
		records:     map[string]legacy.ChatRecord{},
		homes:       map[string]string{},
		owned:       owned,
		checkouts:   map[string]legacy.Workspace{},
		listedAfter: map[string]string{},
		children:    map[string][]string{},
	}
	for i := range facts.Nodes {
		s.nodes[facts.Nodes[i].ID] = &facts.Nodes[i]
	}
	for i := range facts.Chats {
		s.chats[facts.Chats[i].ID] = &facts.Chats[i]
	}
	for _, f := range facts.Folders {
		s.folders[f.ID] = f
	}
	for _, r := range facts.Repos {
		s.repos[r.ID] = r
	}
	for _, r := range records {
		s.records[r.ID] = r
	}
	s.indexWorkspaces(facts.Workspaces)
	s.indexChildren()
	s.indexCheckouts()
	s.adoptLoose(facts.Folders)
	s.indexCheckouts()
	return s
}

func (s sidebar) indexWorkspaces(
	workspaces []legacy.Workspace,
) {
	for _, w := range workspaces {
		s.workspaces[w.ID] = w
		if w.Kind == legacy.KindHome {
			s.homes[w.ProjectID] = w.ID
		}
	}
}

func (s sidebar) worktree(
	id string,
) bool {
	w, known := s.workspaces[id]
	return known && w.Kind != legacy.KindHome && !w.IsDefault && w.Status != legacy.StatusDeleted
}

func (s sidebar) drawnAsItem(
	id string,
) bool {
	_, repo := s.repos[id]
	_, workspace := s.workspaces[id]
	unlisted := repo || workspace && !s.worktree(id)
	return !unlisted && !s.speaksForCheckout(id) && s.known(id)
}

func (s sidebar) speaksForCheckout(
	chat string,
) bool {
	_, known := s.chats[chat]
	return known && s.ownsRow(chat) && !s.worktree(s.checkouts[chat].ID)
}

func (s sidebar) drawnUnder(
	id string,
) (
	parent string,
) {
	if c, known := s.chats[id]; known {
		if s.drawnAsItem(c.Placement.ParentID) {
			return c.Placement.ParentID
		}
		return c.Workspace
	}
	if n, known := s.nodes[id]; known {
		return n.ParentID
	}
	return ""
}

func (s sidebar) nearestCheckoutAbove(
	repo string,
	id string,
) (
	worktree string,
) {
	seen := []string{}
	for s.holds(repo, id) && !slices.Contains(seen, id) {
		if s.worktree(id) {
			return id
		}
		seen = append(seen, id)
		id = s.drawnUnder(id)
	}
	return ""
}

func (s sidebar) firstNonThreadAbove(
	id string,
) (
	holder string,
) {
	seen := []string{}
	for !slices.Contains(seen, id) {
		seen = append(seen, id)
		if workspace, owns := s.owned[id]; owns {
			return workspace
		}
		if _, chat := s.chats[id]; !chat {
			return id
		}
		id = s.drawnUnder(id)
	}
	return ""
}
