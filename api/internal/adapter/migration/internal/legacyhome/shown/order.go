package shown

import (
	"cmp"
	"math"
	"slices"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
)

const (
	folderKind = iota
	branchKind
	chatKind
	repoKind
)

func (s sidebar) rank() {
	rows := append(s.nodeRows(), s.chatRows()...)
	slices.SortFunc(rows, func(
		a row,
		b row,
	) int {
		return cmp.Or(
			cmp.Compare(a.level, b.level),
			cmp.Compare(a.order, b.order),
			cmp.Compare(a.kind, b.kind),
			a.created.Compare(b.created),
			cmp.Compare(a.id, b.id),
		)
	})
	next := map[string]int{}
	for _, r := range rows {
		r.rank(next[r.level])
		next[r.level]++
	}
}

func (s sidebar) nodeRows() (
	rows []row,
) {
	for id, n := range s.nodes {
		r := row{id: id, level: s.levelOf(n.ParentID, ""), order: n.Order, rank: func(at int) { n.Order = at }}
		if f, folder := s.folders[id]; folder {
			r.kind, r.level = folderKind, s.levelOf(n.ParentID, cmp.Or(f.RepositoryID, f.HomeID))
			rows = append(rows, r)
			continue
		}
		if repo, known := s.repos[id]; known {
			r.kind, r.level = repoKind, s.levelOf(n.ParentID, s.homes[repo.ProjectID])
			rows = append(rows, r)
			continue
		}
		if s.branch(id) {
			r.kind, r.created = branchKind, s.workspaces[id].CreatedAt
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
