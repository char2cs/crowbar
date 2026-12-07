package migration

import (
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/domain"
)

const corpusTerminalState = "running"

func (b *corpusBuilder) addTerminalProfiles() {
	b.world.profiles = append(b.world.profiles,
		domain.TerminalProfile{
			ID:              b.id("profile"),
			Name:            "Default",
			StartupCommands: []string{},
		},
		domain.TerminalProfile{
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

func (b *corpusBuilder) addTerminalThread(
	project domain.Project,
	repo domain.Repository,
	workspace domain.Workspace,
) {
	chat := b.addChat(corpusChatSpec{
		Workspace: workspace,
		ParentID:  repo.ID,
		Surface:   domain.SurfaceTerminal,
	})
	session := domain.TerminalSession{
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
