package graph

import (
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/row"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Graph struct {
	folders map[string]folder.Folder
	threads map[thread.ID]folder.Placement
	homes   map[thread.ID]string
	above   map[string]thread.ID
	levels  map[string][]row.Row
}

func New(
	folders map[string]folder.Folder,
	threads map[thread.ID]folder.Placement,
) (
	built Graph,
) {
	built = Graph{
		folders: folders,
		threads: threads,
		homes:   make(map[thread.ID]string, len(folders)),
		above:   make(map[string]thread.ID, len(threads)),
		levels:  map[string][]row.Row{},
	}
	for _, stored := range folders {
		built.house(stored)
	}
	for id, placed := range threads {
		built.hang(id, placed.ParentThread)
	}
	built.cutCircles()
	built.fillLevels()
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

func (g Graph) hang(
	id thread.ID,
	above thread.ID,
) {
	if _, placed := g.threads[above]; placed {
		g.above[g.Row(id.String())] = above
	}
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
	return g.above[g.Row(id)]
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
