package location

import (
	"slices"
)

func Sources() (
	rels []string,
) {
	return []string{
		"state/" + ViewFile,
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
		"state/" + ViewFile,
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
