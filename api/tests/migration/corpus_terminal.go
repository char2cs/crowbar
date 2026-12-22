package migration

import (
	"path/filepath"

	"github.com/char2cs/crowbar/api/tests/migration/legacy"
	"github.com/char2cs/crowbar/api/tests/migration/legacy/terminal"
	"github.com/char2cs/crowbar/api/tests/migration/legacy/thread"
)

const corpusTerminalState = "running"

func addTerminalProfiles(
	b *corpusBuilder,
) {
	b.world.profiles = append(b.world.profiles,
		terminal.Profile{
			ID:              b.id("profile"),
			Name:            "Default",
			StartupCommands: []string{},
		},
		terminal.Profile{
			ID:               b.id("profile"),
			Name:             "Tools",
			Shell:            "/bin/zsh",
			StartupDirectory: b.home,
			StartupCommands:  []string{"clear", "git status"},
			Icon:             "wrench",
			Color:            "#22c55e",
		},
	)
}

func addTerminalThread(
	b *corpusBuilder,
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
		SessionID:    b.id("terminal"),
		ChatID:       chat.ID,
		ProjectID:    project.ID,
		RepoID:       repo.ID,
		CWD:          workspace.WorktreePath,
		Shell:        "/bin/bash",
		ProfileID:    b.world.profiles[0].ID,
		State:        corpusTerminalState,
		CreatedAt:    b.clock(),
		LastActiveAt: b.clock(),
	}
	b.world.sessions = append(b.world.sessions, session)
	storage := filepath.Join("projects", project.ID, repo.ID, "workspaces", chat.ID, "storages", session.SessionID+".buf")
	b.file(storage, "$ echo corpus\ncorpus\n")
}
