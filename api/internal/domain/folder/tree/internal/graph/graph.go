package graph

import (
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Graph struct {
	folders map[string]folder.Folder
	threads map[thread.ID]folder.Placement
	homes   map[thread.ID]string
}

func New(
	folders map[string]folder.Folder,
	threads map[thread.ID]folder.Placement,
) (
	built Graph,
) {
	built = Graph{folders: folders, threads: threads, homes: map[thread.ID]string{}}
	for _, stored := range folders {
		built.house(stored)
	}
	return built
}

func (g Graph) house(
	stored folder.Folder,
) {
	placed, isPlaced := g.threads[stored.ForThread()]
	if stored.Detached || !isPlaced {
		return
	}
	held, taken := g.homes[stored.ForThread()]
	worksInHeld := taken && held == placed.Folder
	comesLater := taken && stored.ID > held && stored.ID != placed.Folder
	if worksInHeld || comesLater {
		return
	}
	g.homes[stored.ForThread()] = stored.ID
}

func (g Graph) Row(
	id string,
) string {
	if home, housed := g.homes[thread.ID(id)]; housed {
		return home
	}
	return id
}

func (g Graph) Thread(
	id string,
) (
	owner thread.ID,
	found bool,
) {
	at := g.Row(id)
	stored, isFolder := g.folders[at]
	if !isFolder {
		_, found = g.threads[thread.ID(at)]
		return thread.ID(at), found
	}
	owner = stored.ForThread()
	home, housed := g.homes[owner]
	return owner, housed && home == at
}

func (g Graph) ParentThread(
	id string,
) thread.ID {
	owner, found := g.Thread(id)
	if !found {
		return ""
	}
	above := g.threads[owner].ParentThread
	_, placed := g.threads[above]
	_, housed := g.homes[owner]
	circles := housed && g.reaches(g.Row(above.String()), g.Row(id))
	if !placed || circles {
		return ""
	}
	return above
}

func (g Graph) Parent(
	id string,
) string {
	if above := g.ParentThread(id); above != "" {
		return g.Row(above.String())
	}
	return g.filedIn(g.Row(id))
}

func (g Graph) filedIn(
	id string,
) string {
	if stored, isFolder := g.folders[id]; isFolder {
		return stored.Parent
	}
	return g.threads[thread.ID(id)].Folder
}

func (g Graph) reaches(
	from string,
	wanted string,
) bool {
	seen := map[string]bool{}
	for at := from; at != "" && !seen[at]; at = g.storedParent(at) {
		if at == wanted {
			return true
		}
		seen[at] = true
	}
	return false
}

func (g Graph) storedParent(
	id string,
) string {
	owner, _ := g.Thread(id)
	above := g.threads[owner].ParentThread
	if _, placed := g.threads[above]; placed {
		return g.Row(above.String())
	}
	return g.filedIn(id)
}

func (g Graph) Above(
	id string,
) (
	rows []string,
) {
	seen := map[string]bool{g.Row(id): true}
	for at := g.Parent(id); at != "" && !seen[at]; at = g.Parent(at) {
		seen[at] = true
		rows = append(rows, at)
	}
	return rows
}
