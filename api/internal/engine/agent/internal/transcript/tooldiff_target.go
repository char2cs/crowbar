package transcript

import (
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	modeltool "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/tool"
)

func toolStartDiff(
	tool *modeltool.Event,
) string {
	if tool.Diff != "" {
		return tool.Diff
	}
	return editDiff(tool.Target, tool.Cwd, tool.EditBefore, tool.EditAfter)
}

func toolResultDiff(
	tool *modeltool.Event,
) string {
	if tool.Diff != "" {
		return tool.Diff
	}
	return patchDiff(tool.Target, tool.Cwd, tool.Patch)
}

func diffName(
	path string,
	cwd string,
) string {
	return strings.TrimPrefix(sessionPath(path, cwd), "/")
}

func toolTarget(
	tool *modeltool.Event,
) string {
	if tool.Kind == ledger.ToolKindRead || tool.Kind == ledger.ToolKindEdit {
		return sessionPath(tool.Target, tool.Cwd)
	}
	return tool.Target
}

func sessionPath(
	path string,
	cwd string,
) string {
	rel, err := filepath.Rel(cwd, path)
	inside := cwd != "" && filepath.IsAbs(path)
	local := err == nil && filepath.IsLocal(rel)
	if inside && local {
		return filepath.ToSlash(rel)
	}
	return path
}
