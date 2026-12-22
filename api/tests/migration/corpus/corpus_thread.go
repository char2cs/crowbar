package corpus

import (
	"cmp"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/internal/draft"

	"github.com/char2cs/crowbar/api/tests/migration/legacy/thread"
	"github.com/char2cs/crowbar/api/tests/migration/legacy/tree"
)

const (
	corpusModel    = "opus"
	corpusEffort   = "high"
	corpusProvider = "claude"
)

func addChat(
	b *draft.Builder,
	spec corpusChatSpec,
) (
	chat thread.ChatRecord,
) {
	id := b.ID("chat")
	number := b.Serial("chat")
	chat = thread.ChatRecord{
		ID:                      id,
		Type:                    cmp.Or(spec.Type, thread.ChatTypeChat),
		WorkspaceID:             spec.Workspace.ID,
		OwnsWorkspace:           spec.OwnsWorkspace,
		Title:                   fmt.Sprintf("%s %d", b.Pick([]string{"Refactor", "Fix", "Explore", "Review", "Plan"}), number),
		TitleLocked:             number%2 == 0,
		CreatedAt:               b.Clock(),
		RepoID:                  spec.Workspace.RepoID,
		Model:                   corpusModel,
		Effort:                  corpusEffort,
		PermissionLevel:         draft.Permission,
		PermissionLevelExplicit: number%3 == 0,
		Surface:                 spec.Surface,
		ProviderID:              cmp.Or(spec.Provider, corpusProvider),
	}
	order := b.Order(spec.ParentID)
	b.World.Chats = append(b.World.Chats, draft.Chat{ChatRecord: chat, ParentID: spec.ParentID, Order: order})
	b.TreeFor(cmp.Or(spec.Tree, spec.Workspace.ProjectID)).Chats[id] = tree.Placement{
		ParentID: spec.ParentID,
		Order:    order,
	}
	addTranscript(b, chat, spec)
	return chat
}
