package admission

import (
	"cmp"
	"fmt"
	"path/filepath"
	"strings"

	ledgertool "github.com/char2cs/crowbar/api/internal/domain/ledger/tool"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/answer"
	modelledger "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/choice"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

const executeKind = "execute"

func leftFolderWrite(
	st modelledger.State,
	ev canonical.Event,
) string {
	left := st.LeftDirs()
	if len(left) == 0 {
		return ""
	}
	kind, target, cwd := aim(st, ev)
	now := st.MovedTo()
	switch kind {
	case ledgertool.KindEdit:
		return leftBehind(left, now, target, cwd)
	case executeKind:
		return commandWithin(left, now, target)
	}
	return ""
}

func commandWithin(
	dirs []string,
	now string,
	command string,
) string {
	for _, word := range strings.Fields(command) {
		if dir := leftBehind(dirs, now, strings.Trim(word, `"'`), ""); dir != "" {
			return dir
		}
	}
	return ""
}

func leftBehind(
	dirs []string,
	now string,
	path string,
	cwd string,
) string {
	dir := within(dirs, path, cwd)
	movedDeeper := within([]string{dir}, now, "") != ""
	if movedDeeper && within([]string{now}, path, cwd) != "" {
		return ""
	}
	return dir
}

func aim(
	st modelledger.State,
	ev canonical.Event,
) (
	kind string,
	target string,
	cwd string,
) {
	switch {
	case ev.Kind == canonical.HookToolPre && ev.Tool != nil:
		return ev.Tool.Kind, ev.Tool.Target, ev.Tool.Cwd
	case ev.Kind == canonical.HookPermission && ev.Choice != nil && ev.Choice.ToolName != "":
		return permissionAim(st, ev)
	}
	return "", "", ""
}

func permissionAim(
	st modelledger.State,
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
	id, _, _ := st.OpenTool(scope, ev.Choice.ToolName, ledgertool.InputKey(ev.Choice.ToolInput))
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

func LeftFolder(
	st modelledger.State,
	agent port.HookAgent,
	ev canonical.Event,
	raw []byte,
	channel model.Channel,
) (
	[]byte,
	bool,
) {
	dir := leftFolderWrite(st, ev)
	if dir == "" {
		return nil, false
	}
	reason := guardReason(dir, st.MovedTo())
	if ev.Kind == canonical.HookPermission {
		reply, err := agent.Answers.RenderAnswer(ev.Kind, raw, answer.Decision{
			Key: choice.OptionDeny, Reason: reason,
		})
		return reply, err == nil
	}
	if channel != model.ChannelHooks {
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
