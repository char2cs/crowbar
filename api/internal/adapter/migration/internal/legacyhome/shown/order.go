package shown

import (
	"cmp"
	"math"
	"slices"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
)

const (
	folderKind = iota
	workspaceKind
	chatKind
	repoKind
)

func (s sidebar) rank() {
	threads := s.chatRows()
	rows := append(s.listedAfterThreads(s.nodeRows(), threads), threads...)
	slices.SortFunc(rows, compareRows)
	next := map[string]int{}
	for _, r := range rows {
		r.rank(next[r.level])
		next[r.level]++
	}
}

func (s sidebar) listedAfterThreads(
	rows []row,
	threads []row,
) []row {
	byID := map[string]row{}
	for _, t := range threads {
		byID[t.id] = t
	}
	for i, r := range rows {
		top, after := byID[s.listedAfter[r.id]]
		if !after {
			continue
		}
		top.afterOrder, top.afterKind, top.afterID = r.order, r.kind, r.id
		top.rank = r.rank
		rows[i] = top
	}
	return rows
}

func (s sidebar) nodeRows() (
	rows []row,
) {
	for id, n := range s.nodes {
		r := row{id: id, order: n.Order, rank: func(at int) { n.Order = at }}
		if f, folder := s.folders[id]; folder {
			ground := cmp.Or(f.RepositoryID, f.HomeID)
			r.kind, r.level = folderKind, s.levelOf(n.ParentID, ground)
			rows = append(rows, r)
			continue
		}
		if repo, known := s.repos[id]; known {
			r.kind, r.level = repoKind, s.levelOf(n.ParentID, s.homes[repo.ProjectID])
			rows = append(rows, r)
			continue
		}
		if s.worktree(id) {
			w := s.workspaces[id]
			r.kind, r.created, r.level = workspaceKind, w.CreatedAt, s.levelOf(n.ParentID, w.RepositoryID)
			rows = append(rows, r)
		}
	}
	return rows
}

func (s sidebar) chatRows() (
	rows []row,
) {
	for id, c := range s.chats {
		if s.ownsRow(id) {
			c.Placement.Order = math.MaxInt32
			continue
		}
		rows = append(rows, row{
			id:      id,
			level:   s.levelOf(c.Placement.ParentID, c.Workspace),
			order:   c.Placement.Order,
			kind:    chatKind,
			created: s.records[id].CreatedAt,
			rank:    func(at int) { c.Placement.Order = at },
		})
	}
	return rows
}

func (s sidebar) ownsRow(
	chat string,
) bool {
	if _, owns := s.owned[chat]; owns {
		return true
	}
	record := s.records[chat]
	w := s.workspaces[record.WorkspaceRef]
	return record.IsWorkspaceOwner && (w.Kind == legacy.KindHome || w.IsDefault)
}

func (s sidebar) levelOf(
	parent string,
	ground string,
) (
	level string,
) {
	if ground != "" && !s.known(parent) {
		parent = ground
	}
	if w := s.workspaces[parent]; w.IsDefault {
		return w.RepositoryID
	}
	return parent
}

func compareRows(
	a row,
	b row,
) int {
	return cmp.Or(
		cmp.Compare(a.level, b.level),
		cmp.Compare(a.order, b.order),
		cmp.Compare(a.kind, b.kind),
		a.created.Compare(b.created),
		cmp.Compare(a.id, b.id),
		cmp.Compare(min(len(a.afterID), 1), min(len(b.afterID), 1)),
		cmp.Compare(a.afterOrder, b.afterOrder),
		cmp.Compare(a.afterKind, b.afterKind),
		cmp.Compare(a.afterID, b.afterID),
	)
}
