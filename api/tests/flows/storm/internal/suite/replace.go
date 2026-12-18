package suite

import (
	"context"

	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/link"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/prepare"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/scene"
)

type Replace struct {
	Args     scene.Args
	Prepare  prepare.Prepare
	Read     string
	ReadArgs scene.Args
}

func ReplaceCases() map[string]Replace {
	return map[string]Replace{
		"access.set": {Args: func(scene.World) map[string]any { return map[string]any{"enabled": false, "address": ""} }, Read: "access.get"},
		"document.put": {
			Args: func(w scene.World) map[string]any {
				return map[string]any{"workspaceId": w.ThreadID, "path": "README.md", "content": "stormed\n"}
			},
			Read: "document.get",
			ReadArgs: func(w scene.World) map[string]any {
				return map[string]any{"workspace": w.ThreadID, "path": "README.md"}
			},
		},
		"home.thread.attachment.append": {
			Prepare: seedUpload,
			Args: func(w scene.World) map[string]any {
				return thread(w, map[string]any{"uploadId": fresh("upload"), "offset": 0, "data": "hello"})
			},
			Read:     "home.thread.get",
			ReadArgs: func(w scene.World) map[string]any { return thread(w, nil) },
		},
		"home.thread.permission-level": {
			Args:     func(w scene.World) map[string]any { return thread(w, map[string]any{"level": "trusted"}) },
			Read:     "home.thread.get",
			ReadArgs: func(w scene.World) map[string]any { return thread(w, nil) },
		},
		"settings.chat.model-manifest-fetch.set": {
			Args: func(scene.World) map[string]any { return map[string]any{"enabled": true} },
			Read: "settings.chat.model-manifest-fetch.get",
		},
		"settings.chat.permission-level.set": {
			Args: func(scene.World) map[string]any { return map[string]any{"level": "trusted"} },
			Read: "settings.chat.permission-level.get",
		},
		"settings.chat.providers.set": {
			Args: func(scene.World) map[string]any {
				return map[string]any{"providers": []map[string]any{
					{"id": "claude", "disabled": false},
					{"id": "codex", "disabled": true},
					{"id": "hermes", "disabled": false},
				}}
			},
			Read: "settings.chat.providers.get",
		},
		"settings.terminal.profile.set": {
			Prepare: seedProfile,
			Args:    func(scene.World) map[string]any { return profile() },
			Read:    "settings.terminal.profile.get",
			ReadArgs: func(scene.World) map[string]any {
				return map[string]any{"id": fresh("profile")}
			},
		},
		"settings.terminal.theme.set": {
			Args: func(scene.World) map[string]any { return map[string]any{"bg": "#101010", "fg": "#eeeeee"} },
			Read: "settings.terminal.theme.get",
		},
		"space.icon.emoji": {
			Args:     func(w scene.World) map[string]any { return space(w, map[string]any{"emoji": "🚀"}) },
			Read:     "home.get",
			ReadArgs: func(w scene.World) map[string]any { return space(w, nil) },
		},
		"space.icon.set": {
			Prepare: seedIcon,
			Args: func(w scene.World) map[string]any {
				return space(w, map[string]any{"path": w.SpaceDir + "/" + iconName})
			},
			Read:     "home.get",
			ReadArgs: func(w scene.World) map[string]any { return space(w, nil) },
		},
	}
}

func profile() map[string]any {
	return map[string]any{"id": fresh("profile"), "name": "login shell", "shell": "/bin/sh", "startupCommands": []string{}}
}

func seedProfile(
	ctx context.Context,
	env link.Env,
	world scene.World,
) (
	scene.World,
	error,
) {
	_, err := callOK(ctx, env, "settings.terminal.profile.create", profile())
	return world, err
}
