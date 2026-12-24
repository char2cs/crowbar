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
	threads := s.chatRows()
	rows := append(s.hungAfter(s.nodeRows(), threads), threads...)
	slices.SortFunc(rows, compareRows)
	next := map[string]int{}
	for _, r := range rows {
		r.rank(next[r.level])
		next[r.level]++
	}
}

func (s sidebar) hungAfter(
	rows []row,
	threads []row,
) []row {
	byID := map[string]row{}
	for _, t := range threads {
		byID[t.id] = t
	}
	for i, r := range rows {
		top, hung := byID[s.hung[r.id]]
		if !hung {
			continue
		}
		top.after, top.rank = tail{order: r.order, kind: r.kind, id: r.id}, r.rank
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
			if ground == "" {
				ground = s.homeFor(id)
			}
			r.kind, r.level = folderKind, s.levelOf(n.ParentID, ground)
			rows = append(rows, r)
			continue
		}
		if repo, known := s.repos[id]; known {
			r.kind, r.level = repoKind, s.levelOf(n.ParentID, s.homes[repo.ProjectID])
			rows = append(rows, r)
			continue
		}
		if s.branch(id) {
			w := s.workspaces[id]
			r.kind, r.created, r.level = branchKind, w.CreatedAt, s.levelOf(n.ParentID, w.RepositoryID)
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
