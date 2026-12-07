package migration

import (
	"strconv"

	"github.com/char2cs/crowbar/api/internal/domain"
)

const (
	corpusThreadsPerWorkspace = 50
	corpusNestEvery           = 4
)

func (b *corpusBuilder) addBulk(
	count int,
) {
	if count == 0 {
		return
	}
	project, _ := b.addProject(domain.Project{Name: "bulk"})
	repo, checkout := b.addRepo(corpusRepoSpec{Project: project, Name: "bulk-repo"})
	targets := []domain.Workspace{checkout}
	parents := map[string]string{checkout.ID: repo.ID}
	worktrees := count / corpusThreadsPerWorkspace
	for index := range worktrees {
		ws, _ := b.addBranch(b.addProvisioned(project, repo, "bulk/"+strconv.Itoa(index)))
		targets = append(targets, ws)
		parents[ws.ID] = ws.ID
	}
	last := map[string]string{}
	for index := range count - worktrees {
		target := targets[index%len(targets)]
		parent := parents[target.ID]
		if index%corpusNestEvery == 0 && last[target.ID] != "" {
			parent = last[target.ID]
		}
		last[target.ID] = b.addChat(corpusChatSpec{Workspace: target, ParentID: parent}).ID
	}
}
