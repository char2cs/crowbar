package migration

import (
	"path/filepath"
)

const corpusTerminalState = "running"

func addTerminalProfiles(
	b *corpusBuilder,
) {
	b.world.profiles = append(b.world.profiles,
		legacyTerminalProfile{
			ID:              b.id("profile"),
			Name:            "Default",
			StartupCommands: []string{},
		},
		legacyTerminalProfile{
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
	project legacyProject,
	repo legacyRepository,
	workspace legacyWorkspace,
) {
	chat := addChat(b, corpusChatSpec{
		Workspace: workspace,
		ParentID:  repo.ID,
		Surface:   legacySurfaceTerminal,
	})
	session := legacyTerminalSession{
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
