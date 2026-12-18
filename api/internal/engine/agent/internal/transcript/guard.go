package transcript

import (
	"cmp"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/answer"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/choice"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/hook"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

const executeKind = "execute"

func leftFolderWrite(
	st ledger.State,
	ev canonical.Event,
) string {
	left := st.LeftDirs()
	if len(left) == 0 {
		return ""
	}
	kind, target, cwd := aim(st, ev)
	switch kind {
	case ledger.ToolKindEdit:
		return within(left, target, cwd)
	case executeKind:
		return commandWithin(left, target)
	}
	return ""
}

func commandWithin(
	dirs []string,
	command string,
) string {
	for _, word := range strings.Fields(command) {
		if dir := within(dirs, strings.Trim(word, `"'`), ""); dir != "" {
			return dir
		}
	}
	return ""
}

func aim(
	st ledger.State,
	ev canonical.Event,
) (
	kind string,
	target string,
	cwd string,
) {
	switch {
	case ev.Kind == hook.ToolPre && ev.Tool != nil:
		return ev.Tool.Kind, ev.Tool.Target, ev.Tool.Cwd
	case ev.Kind == hook.Permission && ev.Choice != nil && ev.Choice.ToolName != "":
		return permissionAim(st, ev)
	}
	return "", "", ""
}

func permissionAim(
	st ledger.State,
	ev canonical.Event,
) (
	kind string,
	target string,
	cwd string,
) {
	scope := ""
	if st.ScopeOpen(ev.SessionID) {
		scope = ev.SessionID
	}
	id, _, _ := st.OpenTool(scope, ev.Choice.ToolName, ledger.InputKey(ev.Choice.ToolInput))
	kind, aimed := st.ToolAim(scope, id)
	return kind, cmp.Or(ev.Choice.ToolTarget, aimed), ""
}

func within(
	dirs []string,
	path string,
	cwd string,
) string {
	if path == "" {
		return ""
	}
	if !filepath.IsAbs(path) {
		if cwd == "" {
			return ""
		}
		path = filepath.Join(cwd, path)
	}
	path = filepath.Clean(path)
	for _, dir := range dirs {
		if path == dir || strings.HasPrefix(path, dir+string(filepath.Separator)) {
			return dir
		}
	}
	return ""
}

func guardLeftFolder(
	st ledger.State,
	agent port.HookAgent,
	ev canonical.Event,
	raw []byte,
	channel session.Channel,
) (
	[]byte,
	bool,
) {
	dir := leftFolderWrite(st, ev)
	if dir == "" {
		return nil, false
	}
	reason := guardReason(dir, st.MovedTo())
	if ev.Kind == hook.Permission {
		reply, err := agent.Answers.RenderAnswer(ev.Kind, raw, answer.Decision{
			Key: choice.OptionDeny, Reason: reason,
		})
		return reply, err == nil
	}
	if channel != session.ChannelHooks {
		return nil, false
	}
	body, ok := agent.Answers.ToolDenial(reason)
	return []byte(body), ok
}

func guardReason(
	dir string,
	now string,
) string {
	return fmt.Sprintf("Crowbar moved this conversation out of %s; it is no longer yours to write to. "+
		"Work in %s instead.", dir, now)
}
