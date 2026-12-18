package place

import (
	"path/filepath"
	"slices"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/viewdb"
	"github.com/char2cs/crowbar/api/internal/core/home"
)

func Sources() (
	rels []string,
) {
	return []string{
		"state/" + viewdb.File,
		"state/events/agent_chat.db",
		"state/events/agent_chat_snapshots.db",
		"state/store/agent_chat.db",
		"state/store/chat_ledger.db",
	}
}

func HandedOffSources() (
	rels []string,
) {
	return []string{
		"state/" + viewdb.File,
		"state/events/agent_chat.db",
		"state/store/agent_chat.db",
	}
}

func ReleasedSources() (
	rels []string,
) {
	return slices.DeleteFunc(Sources(), func(rel string) bool {
		return slices.Contains(HandedOffSources(), rel)
	})
}

func Source(
	h home.Home,
	rel string,
) (
	path string,
) {
	return filepath.Join(h.Root(), filepath.FromSlash(rel))
}

func Target(
	h home.Home,
	file string,
) (
	path string,
) {
	return filepath.Join(h.Store(), file)
}
