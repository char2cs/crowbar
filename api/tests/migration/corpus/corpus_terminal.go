package corpus

import (
	"path/filepath"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/internal/draft"

	"github.com/char2cs/crowbar/api/tests/migration/legacy"
	"github.com/char2cs/crowbar/api/tests/migration/legacy/terminal"
	"github.com/char2cs/crowbar/api/tests/migration/legacy/thread"
)

const corpusTerminalState = "running"

func addTerminalProfiles(
	b *draft.Builder,
) {
	b.World.Profiles = append(b.World.Profiles,
		terminal.Profile{
			ID:              b.ID("profile"),
			Name:            "Default",
			StartupCommands: []string{},
		},
		terminal.Profile{
			ID:               b.ID("profile"),
			Name:             "Tools",
			Shell:            "/bin/zsh",
			StartupDirectory: b.Home,
			StartupCommands:  []string{"clear", "git status"},
			Icon:             "wrench",
			Color:            "#22c55e",
		},
	)
}

func addTerminalThread(
	b *draft.Builder,
	project legacy.Project,
	repo legacy.Repository,
	workspace legacy.Workspace,
) {
	chat := addChat(b, corpusChatSpec{
		Workspace: workspace,
		ParentID:  repo.ID,
		Surface:   thread.SurfaceTerminal,
	})
	session := terminal.Session{
		SessionID:    b.ID("terminal"),
		ChatID:       chat.ID,
		ProjectID:    project.ID,
		RepoID:       repo.ID,
		CWD:          workspace.WorktreePath,
		Shell:        "/bin/bash",
		ProfileID:    b.World.Profiles[0].ID,
		State:        corpusTerminalState,
		CreatedAt:    b.Clock(),
		LastActiveAt: b.Clock(),
	}
	b.World.Sessions = append(b.World.Sessions, session)
	storage := filepath.Join("projects", project.ID, repo.ID, "workspaces", chat.ID, "storages", session.SessionID+".buf")
	b.File(storage, "$ echo corpus\ncorpus\n")
}
