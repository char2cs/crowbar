package suite

import (
	"errors"
	"fmt"
	"maps"
	"net/http"
	"slices"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/route"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/scene"
)

var (
	ErrNoCase    = errors.New("storm: mutating route has no storm case")
	ErrStaleCase = errors.New("storm: storm case names no mutating route")
)

func CheckCovered(
	routes []route.Route,
	cases map[string]scene.Args,
) (
	err error,
) {
	return covered(routes, slices.Collect(maps.Keys(cases)))
}

func CheckReplacingCovered(
	routes []route.Route,
	cases map[string]Replace,
) (
	err error,
) {
	return covered(routes, slices.Collect(maps.Keys(cases)))
}

func covered(
	routes []route.Route,
	cased []string,
) (
	err error,
) {
	named := map[string]bool{}
	for _, way := range routes {
		named[way.Action] = true
		if !slices.Contains(cased, way.Action) {
			err = errors.Join(err, fmt.Errorf("check covered: %q: %w", way.Action, ErrNoCase))
		}
	}
	slices.Sort(cased)
	for _, action := range cased {
		if !named[action] {
			err = errors.Join(err, fmt.Errorf("check covered: %q: %w", action, ErrStaleCase))
		}
	}
	return err
}

func Cases() (
	cases map[string]scene.Args,
) {
	cases = map[string]scene.Args{}
	for action, args := range threadCases() {
		cases[action] = args
	}
	for action, args := range spaceCases() {
		cases[action] = args
	}
	for action, args := range fileCases() {
		cases[action] = args
	}
	for action, args := range systemCases() {
		cases[action] = args
	}
	return cases
}

func thread(
	world scene.World,
	extra map[string]any,
) (
	args map[string]any,
) {
	args = map[string]any{"projectId": world.SpaceID, "id": world.ThreadID}
	maps.Copy(args, extra)
	return args
}

func space(
	world scene.World,
	extra map[string]any,
) (
	args map[string]any,
) {
	args = map[string]any{"projectId": world.SpaceID}
	maps.Copy(args, extra)
	return args
}

func threadCases() map[string]scene.Args {
	return map[string]scene.Args{
		"home.thread.create": func(w scene.World) map[string]any {
			return space(w, map[string]any{"id": fresh("home.thread.create"), "provider": "claude"})
		},
		"thread.create": func(w scene.World) map[string]any {
			return space(w, map[string]any{"id": fresh("thread.create"), "provider": "claude"})
		},
		"home.thread.delete":               func(w scene.World) map[string]any { return thread(w, nil) },
		"home.thread.queue-send":           func(w scene.World) map[string]any { return thread(w, nil) },
		"home.thread.rename":               func(w scene.World) map[string]any { return thread(w, map[string]any{"title": "Release notes"}) },
		"thread.rename":                    func(w scene.World) map[string]any { return thread(w, map[string]any{"title": "feature search"}) },
		"home.thread.prompt":               func(w scene.World) map[string]any { return thread(w, prompt("home.thread.prompt")) },
		"thread.prompt":                    func(w scene.World) map[string]any { return thread(w, prompt("thread.prompt")) },
		"home.thread.stop":                 func(w scene.World) map[string]any { return thread(w, nil) },
		"home.thread.resume":               func(w scene.World) map[string]any { return thread(w, nil) },
		"home.thread.compact":              func(w scene.World) map[string]any { return thread(w, nil) },
		"home.thread.switch":               func(w scene.World) map[string]any { return thread(w, map[string]any{"provider": "codex"}) },
		"home.thread.switch-to-native":     func(w scene.World) map[string]any { return thread(w, nil) },
		"home.thread.switch-to-terminal":   func(w scene.World) map[string]any { return thread(w, nil) },
		"home.thread.selection":            func(w scene.World) map[string]any { return thread(w, map[string]any{"model": "opus"}) },
		"home.thread.retract":              func(w scene.World) map[string]any { return thread(w, map[string]any{"requestId": fresh("retract")}) },
		"home.thread.unqueue":              func(w scene.World) map[string]any { return thread(w, map[string]any{"requestId": fresh("unqueue")}) },
		"home.thread.shell-stop":           func(w scene.World) map[string]any { return thread(w, map[string]any{"shellId": "dev-server"}) },
		"home.thread.terminal-wait-answer": func(w scene.World) map[string]any { return thread(w, map[string]any{"answerId": w.AnswerID}) },
		"home.thread.choice-answer": func(w scene.World) map[string]any {
			return thread(w, map[string]any{"choiceId": w.ChoiceID, "optionIds": []string{"allow"}})
		},
		"home.thread.placement": func(w scene.World) map[string]any {
			return thread(w, map[string]any{"repoId": fresh("repo"), "parentId": "", "order": 0})
		},
		"thread.placement": func(w scene.World) map[string]any {
			return thread(w, map[string]any{"repoId": fresh("repo"), "parentId": "", "order": 0})
		},
		"thread.move-cancel": func(w scene.World) map[string]any { return thread(w, map[string]any{"repoId": fresh("repo")}) },
		"thread.kill": func(w scene.World) map[string]any {
			return space(w, map[string]any{"chatId": w.ThreadID})
		},
		"thread.retry-provision": func(w scene.World) map[string]any {
			return space(w, map[string]any{"chatId": w.ThreadID})
		},
		"home.thread.attachment.begin": func(w scene.World) map[string]any {
			return thread(w, map[string]any{"attachmentId": fresh("attachment"), "fileName": "big.txt", "size": len(uploadBody)})
		},
		"home.thread.attachment.abort": func(w scene.World) map[string]any {
			return thread(w, map[string]any{"uploadId": fresh("attachment")})
		},
		"home.thread.attachment.complete": func(w scene.World) map[string]any {
			return thread(w, map[string]any{"uploadId": fresh("upload"), "fileName": "big.txt", "size": len(uploadBody)})
		},
		"home.thread.attachment.upload": func(w scene.World) map[string]any {
			return thread(w, map[string]any{"attachmentId": fresh("upload"), "path": w.SpaceDir + "/README.md"})
		},
		"thread.runner.hook": func(w scene.World) map[string]any {
			return space(w, map[string]any{"segid": fresh("segment"), "provider": "claude", "event": "SessionStart"})
		},
		"thread.runner.mcp": func(w scene.World) map[string]any {
			return map[string]any{"segid": fresh("segment"), "server": "crw"}
		},
	}
}

func prompt(
	label string,
) map[string]any {
	return map[string]any{"text": "count to ten", "clientRequestId": fresh(label)}
}

func spaceCases() map[string]scene.Args {
	return map[string]scene.Args{
		"space.create": func(w scene.World) map[string]any {
			return map[string]any{"name": "storm-created", "path": w.SpareDir}
		},
		"space.delete":       func(w scene.World) map[string]any { return space(w, nil) },
		"space.update":       func(w scene.World) map[string]any { return space(w, map[string]any{"name": "renamed"}) },
		"space.icon.delete":  func(w scene.World) map[string]any { return space(w, nil) },
		"home.folder.create": func(w scene.World) map[string]any { return space(w, map[string]any{"name": "New folder"}) },
		"home.folder.delete": func(w scene.World) map[string]any {
			return space(w, map[string]any{"folderId": w.FolderID})
		},
		"home.folder.update": func(w scene.World) map[string]any {
			return space(w, map[string]any{"folderId": w.FolderID, "name": "Renamed"})
		},
		"git.folder.retry":       func(w scene.World) map[string]any { return space(w, map[string]any{"folderId": fresh("folder")}) },
		"home.terminal.create":   func(w scene.World) map[string]any { return space(w, nil) },
		"thread.terminal.create": func(w scene.World) map[string]any { return map[string]any{"id": w.ThreadID} },
		"home.terminal.delete": func(w scene.World) map[string]any {
			return space(w, map[string]any{"sessionId": w.SessionID})
		},
	}
}

func fileCases() map[string]scene.Args {
	return map[string]scene.Args{
		"home.file.create": func(w scene.World) map[string]any {
			return space(w, map[string]any{"path": "notes.md", "type": "file"})
		},
		"home.file.copy": func(w scene.World) map[string]any {
			return space(w, map[string]any{"sourcePath": "README.md", "destPath": "copy.md"})
		},
		"home.file.move": func(w scene.World) map[string]any {
			return space(w, map[string]any{"path": "README.md", "newPath": "moved.md"})
		},
		"home.file.delete": func(w scene.World) map[string]any { return space(w, map[string]any{"path": "README.md"}) },
		"chat.search": func(w scene.World) map[string]any {
			return map[string]any{"chatId": w.ThreadID, "query": "Hello"}
		},
		"chat.search.replace": func(w scene.World) map[string]any {
			return map[string]any{"chatId": w.ThreadID, "query": "Hello", "replacement": "Goodbye", "scope": "file:README.md"}
		},
	}
}

func systemCases() map[string]scene.Args {
	return map[string]scene.Args{
		"extension.enable":  func(scene.World) map[string]any { return map[string]any{"id": "git"} },
		"extension.disable": func(scene.World) map[string]any { return map[string]any{"id": "git"} },
		"extension.action": func(w scene.World) map[string]any {
			return map[string]any{"id": "git", "actionId": "git.add-repo", "origin": "user", "spaceId": w.RepoSpace, "values": map[string]any{"path": w.RepoDir, "name": "app"}}
		},
		"git.action": func(w scene.World) map[string]any {
			return map[string]any{"actionId": "git.add-repo", "origin": "user", "spaceId": w.RepoSpace, "values": map[string]any{"path": w.RepoDir, "name": "app"}}
		},
		"client.delete":                    func(w scene.World) map[string]any { return map[string]any{"id": w.ClientID} },
		"operation.delete":                 func(scene.World) map[string]any { return map[string]any{"id": fresh("operation")} },
		"legacy.thread.send":               func(w scene.World) map[string]any { return map[string]any{"id": w.ThreadID} },
		"perf.post":                        func(scene.World) map[string]any { return map[string]any{} },
		"permission.approve":               func(scene.World) map[string]any { return map[string]any{"extension": "git", "grant": "process:git"} },
		"permission.revoke":                func(scene.World) map[string]any { return map[string]any{"id": "git:process:git"} },
		"pair.code":                        func(scene.World) map[string]any { return map[string]any{} },
		"pair.redeem":                      func(scene.World) map[string]any { return map[string]any{"code": "000000", "name": "storm"} },
		"settings.chat.descriptor.add":     func(scene.World) map[string]any { return descriptor("stormstub") },
		"settings.chat.descriptor.delete":  func(scene.World) map[string]any { return map[string]any{"id": removedID} },
		"settings.terminal.profile.create": func(scene.World) map[string]any { return profile() },
	}
}

func fresh(
	label string,
) string {
	return uuid.NewSHA1(uuid.NameSpaceURL, []byte("storm/"+label)).String()
}

func Rejections() map[string]int {
	return map[string]int{
		"git.folder.retry":   http.StatusNotFound,
		"legacy.thread.send": http.StatusUpgradeRequired,
		"operation.delete":   http.StatusNotFound,
		"perf.post":          http.StatusBadRequest,
		"pair.redeem":        http.StatusUnauthorized,
		"thread.runner.hook": http.StatusUnauthorized,
		"thread.runner.mcp":  http.StatusUnauthorized,
	}
}

func descriptor(
	id string,
) map[string]any {
	return map[string]any{
		"id":              id,
		"spawn":           map[string]any{"cmd": "true", "interactive_required": true},
		"hooks_injection": []map[string]any{{"set_env": map[string]any{"name": "H", "value": "{hook_curl} {hook_url}"}}},
		"events": map[string]any{
			"session_start": map[string]any{"in": "s", "map": map[string]any{"session_id": "s"}},
			"user_prompt":   map[string]any{"in": "u", "map": map[string]any{"session_id": "s", "message": "p"}},
			"turn_stop":     map[string]any{"in": "t", "map": map[string]any{"session_id": "s", "message": "m"}},
		},
		"runtime": map[string]any{"transport": "hooks", "hooks": map[string]any{"format": "json"}},
		"surfaces": map[string]any{
			"chat":     map[string]any{"channel": "hooks", "start_here": true},
			"terminal": map[string]any{"channel": "hooks", "start_here": true},
		},
	}
}
