package migration

import (
	"path/filepath"
	"slices"

	"github.com/char2cs/crowbar/api/internal/core/home"
)

func splitSources() (
	rels []string,
) {
	return []string{
		"state/" + viewDBFile,
		"state/events/agent_chat.db",
		"state/events/agent_chat_snapshots.db",
		"state/store/agent_chat.db",
		"state/store/chat_ledger.db",
	}
}

func handedOffSources() (
	rels []string,
) {
	return []string{
		"state/" + viewDBFile,
		"state/events/agent_chat.db",
		"state/store/agent_chat.db",
	}
}

func releasedSources() (
	rels []string,
) {
	return slices.DeleteFunc(splitSources(), func(rel string) bool {
		return slices.Contains(handedOffSources(), rel)
	})
}

func sourcePath(
	h home.Home,
	rel string,
) (
	path string,
) {
	return filepath.Join(h.Root(), filepath.FromSlash(rel))
}

func targetPath(
	h home.Home,
	file string,
) (
	path string,
) {
	return filepath.Join(h.Store(), file)
}
