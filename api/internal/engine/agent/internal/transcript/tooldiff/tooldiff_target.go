package tooldiff

import (
	"path/filepath"
	"strings"

	modeltool "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/tool"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

func ToolStartDiff(
	tool *modeltool.Event,
) string {
	if tool.Diff != "" {
		return tool.Diff
	}
	return editDiff(tool.Target, tool.Cwd, tool.EditBefore, tool.EditAfter)
}

func ToolResultDiff(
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
	return strings.TrimPrefix(SessionPath(path, cwd), "/")
}

func ToolTarget(
	tool *modeltool.Event,
) string {
	if tool.Kind == ledger.ToolKindRead || tool.Kind == ledger.ToolKindEdit {
		return SessionPath(tool.Target, tool.Cwd)
	}
	return tool.Target
}

func SessionPath(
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
