package storm

import (
	"errors"
	"fmt"
	"maps"
	"net/http"
	"slices"

	"github.com/google/uuid"
)

var (
	ErrNoCase    = errors.New("storm: mutating route has no storm case")
	ErrStaleCase = errors.New("storm: storm case names no mutating route")
)

type Args func(world World) map[string]any

func CheckCovered(
	routes []Route,
	cases map[string]Args,
) (
	err error,
) {
	return covered(routes, slices.Collect(maps.Keys(cases)))
}

func CheckReplacingCovered(
	routes []Route,
	cases map[string]Replace,
) (
	err error,
) {
	return covered(routes, slices.Collect(maps.Keys(cases)))
}

func covered(
	routes []Route,
	cased []string,
) (
	err error,
) {
	named := map[string]bool{}
	for _, route := range routes {
		named[route.Action] = true
		if !slices.Contains(cased, route.Action) {
			err = errors.Join(err, fmt.Errorf("check covered: %q: %w", route.Action, ErrNoCase))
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

func Cases() map[string]Args {
	cases := map[string]Args{}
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
	world World,
	extra map[string]any,
) map[string]any {
	args := map[string]any{"projectId": world.SpaceID, "id": world.ThreadID}
	maps.Copy(args, extra)
	return args
}

func space(
	world World,
	extra map[string]any,
) map[string]any {
	args := map[string]any{"projectId": world.SpaceID}
	maps.Copy(args, extra)
	return args
}

func threadCases() map[string]Args {
	return map[string]Args{
		"home.thread.create": func(w World) map[string]any {
			return space(w, map[string]any{"id": fresh("home.thread.create"), "provider": "claude"})
		},
		"thread.create": func(w World) map[string]any {
			return space(w, map[string]any{"id": fresh("thread.create"), "provider": "claude"})
		},
		"home.thread.delete":               func(w World) map[string]any { return thread(w, nil) },
		"home.thread.rename":               func(w World) map[string]any { return thread(w, map[string]any{"title": "Release notes"}) },
		"thread.rename":                    func(w World) map[string]any { return thread(w, map[string]any{"title": "feature search"}) },
		"home.thread.prompt":               func(w World) map[string]any { return thread(w, prompt("home.thread.prompt")) },
		"thread.prompt":                    func(w World) map[string]any { return thread(w, prompt("thread.prompt")) },
		"home.thread.stop":                 func(w World) map[string]any { return thread(w, nil) },
		"home.thread.resume":               func(w World) map[string]any { return thread(w, nil) },
		"home.thread.compact":              func(w World) map[string]any { return thread(w, nil) },
		"home.thread.switch":               func(w World) map[string]any { return thread(w, map[string]any{"provider": "codex"}) },
		"home.thread.switch-to-native":     func(w World) map[string]any { return thread(w, nil) },
		"home.thread.switch-to-terminal":   func(w World) map[string]any { return thread(w, nil) },
		"home.thread.selection":            func(w World) map[string]any { return thread(w, map[string]any{"model": "opus"}) },
		"home.thread.retract":              func(w World) map[string]any { return thread(w, map[string]any{"requestId": fresh("retract")}) },
		"home.thread.shell-stop":           func(w World) map[string]any { return thread(w, map[string]any{"shellId": "dev-server"}) },
		"home.thread.terminal-wait-answer": func(w World) map[string]any { return thread(w, map[string]any{"answerId": "nope"}) },
		"home.thread.choice-answer": func(w World) map[string]any {
			return thread(w, map[string]any{"choiceId": fresh("choice"), "optionIds": []string{"allow"}})
		},
		"home.thread.placement": func(w World) map[string]any {
			return thread(w, map[string]any{"parentId": "", "order": 0})
		},
		"thread.placement": func(w World) map[string]any {
			return thread(w, map[string]any{"repoId": fresh("repo"), "parentId": "", "order": 0})
		},
		"thread.move-cancel": func(w World) map[string]any { return thread(w, map[string]any{"repoId": fresh("repo")}) },
		"thread.kill": func(w World) map[string]any {
			return space(w, map[string]any{"chatId": w.ThreadID})
		},
		"thread.retry-provision": func(w World) map[string]any {
			return space(w, map[string]any{"chatId": w.ThreadID})
		},
		"home.thread.attachment.begin": func(w World) map[string]any {
			return thread(w, map[string]any{"attachmentId": fresh("attachment"), "fileName": "big.txt", "size": 11})
		},
		"home.thread.attachment.abort": func(w World) map[string]any {
			return thread(w, map[string]any{"uploadId": fresh("attachment")})
		},
		"home.thread.attachment.complete": func(w World) map[string]any {
			return thread(w, map[string]any{"uploadId": fresh("attachment"), "fileName": "big.txt", "size": 11})
		},
		"home.thread.attachment.upload": func(w World) map[string]any {
			return thread(w, map[string]any{"attachmentId": fresh("upload"), "path": w.SpaceDir + "/README.md"})
		},
		"thread.runner.hook": func(w World) map[string]any {
			return space(w, map[string]any{"segid": fresh("segment"), "provider": "claude", "event": "SessionStart"})
		},
		"thread.runner.mcp": func(w World) map[string]any {
			return map[string]any{"segid": fresh("segment"), "server": "crw"}
		},
	}
}

func prompt(
	label string,
) map[string]any {
	return map[string]any{"text": "count to ten", "clientRequestId": fresh(label)}
}

func spaceCases() map[string]Args {
	return map[string]Args{
		"space.create": func(w World) map[string]any {
			return map[string]any{"name": "storm-created", "path": w.SpareDir}
		},
		"space.delete":       func(w World) map[string]any { return space(w, nil) },
		"space.update":       func(w World) map[string]any { return space(w, map[string]any{"name": "renamed"}) },
		"space.icon.delete":  func(w World) map[string]any { return space(w, nil) },
		"home.folder.create": func(w World) map[string]any { return space(w, map[string]any{"name": "New folder"}) },
		"home.folder.update": func(w World) map[string]any {
			return space(w, map[string]any{"folderId": fresh("folder"), "name": "Renamed"})
		},
		"git.folder.retry":     func(w World) map[string]any { return space(w, map[string]any{"folderId": fresh("folder")}) },
		"home.terminal.create": func(w World) map[string]any { return space(w, nil) },
		"home.terminal.delete": func(w World) map[string]any {
			return space(w, map[string]any{"sessionId": "does-not-exist"})
		},
	}
}

func fileCases() map[string]Args {
	return map[string]Args{
		"home.file.create": func(w World) map[string]any {
			return space(w, map[string]any{"path": "notes.md", "type": "file"})
		},
		"home.file.copy": func(w World) map[string]any {
			return space(w, map[string]any{"sourcePath": "README.md", "destPath": "copy.md"})
		},
		"home.file.move": func(w World) map[string]any {
			return space(w, map[string]any{"path": "README.md", "newPath": "moved.md"})
		},
		"home.file.delete": func(w World) map[string]any { return space(w, map[string]any{"path": "README.md"}) },
		"chat.search": func(w World) map[string]any {
			return map[string]any{"chatId": w.ThreadID, "query": "Hello"}
		},
		"chat.search.replace": func(w World) map[string]any {
			return map[string]any{"chatId": w.ThreadID, "query": "Hello", "replacement": "Goodbye", "scope": "file:README.md"}
		},
	}
}

func systemCases() map[string]Args {
	return map[string]Args{
		"extension.enable":  func(World) map[string]any { return map[string]any{"id": "git"} },
		"extension.disable": func(World) map[string]any { return map[string]any{"id": "git"} },
		"extension.action": func(w World) map[string]any {
			return map[string]any{"id": "git", "actionId": "git.add-repo", "origin": "user", "values": map[string]any{"path": w.SpareDir, "name": "app"}}
		},
		"git.action": func(w World) map[string]any {
			return map[string]any{"actionId": "git.add-repo", "origin": "user", "spaceId": w.SpaceID, "values": map[string]any{"path": w.SpareDir, "name": "app"}}
		},
		"client.delete":    func(World) map[string]any { return map[string]any{"id": fresh("client")} },
		"operation.delete": func(World) map[string]any { return map[string]any{"id": fresh("operation")} },
		"perf.post":        func(World) map[string]any { return map[string]any{} },
		"pair.code":        func(World) map[string]any { return map[string]any{} },
		"pair.redeem":      func(World) map[string]any { return map[string]any{"code": "000000", "name": "storm"} },
		"settings.chat.descriptor.add": func(World) map[string]any {
			return map[string]any{"id": "stormstub", "spawn": map[string]any{"cmd": "true", "interactive_required": true}}
		},
		"settings.terminal.profile.create": func(World) map[string]any { return profile() },
	}
}

func fresh(
	label string,
) string {
	return uuid.NewSHA1(uuid.NameSpaceURL, []byte("storm/"+label)).String()
}

func Rejections() map[string]int {
	return map[string]int{
		"client.delete":                    http.StatusNotFound,
		"extension.action":                 http.StatusNotFound,
		"git.folder.retry":                 http.StatusNotFound,
		"home.folder.update":               http.StatusNotFound,
		"home.terminal.delete":             http.StatusNotFound,
		"home.thread.attachment.complete":  http.StatusNotFound,
		"home.thread.choice-answer":        http.StatusConflict,
		"home.thread.compact":              http.StatusUnprocessableEntity,
		"home.thread.retract":              http.StatusNotFound,
		"home.thread.shell-stop":           http.StatusConflict,
		"home.thread.terminal-wait-answer": http.StatusConflict,
		"operation.delete":                 http.StatusNotFound,
		"perf.post":                        http.StatusBadRequest,
		"pair.code":                        http.StatusConflict,
		"pair.redeem":                      http.StatusUnauthorized,
		"settings.chat.descriptor.add":     http.StatusUnprocessableEntity,
		"thread.runner.hook":               http.StatusUnauthorized,
		"thread.runner.mcp":                http.StatusUnauthorized,
		"document.put":                     http.StatusNotFound,
		"home.thread.attachment.append":    http.StatusNotFound,
		"settings.terminal.profile.set":    http.StatusNotFound,
	}
}
