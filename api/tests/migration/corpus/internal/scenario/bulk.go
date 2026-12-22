package scenario

import (
	"strconv"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/internal/space"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/internal/history"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/internal/draft"

	"github.com/char2cs/crowbar/api/tests/migration/legacy"
)

const (
	corpusThreadsPerWorkspace = 50
	corpusNestEvery           = 4
)

func AddBulk(
	b *draft.Builder,
	count int,
) {
	if count == 0 {
		return
	}
	project, _ := space.AddProject(b, legacy.Project{Name: "bulk"})
	repo, checkout := space.AddRepo(b, space.RepoSpec{Project: project, Name: "bulk-repo"})
	targets := []legacy.Workspace{checkout}
	parents := map[string]string{checkout.ID: repo.ID}
	worktrees := count / corpusThreadsPerWorkspace
	for index := range worktrees {
		ws, _ := space.AddBranch(b, space.Provisioned(project, repo, "bulk/"+strconv.Itoa(index)))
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
		last[target.ID] = history.AddChat(b, history.ChatSpec{Workspace: target, ParentID: parent}).ID
	}
}
