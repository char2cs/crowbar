package migration

import (
	"cmp"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/migration/legacy/thread"
	"github.com/char2cs/crowbar/api/tests/migration/legacy/tree"
)

const (
	corpusModel      = "opus"
	corpusEffort     = "high"
	corpusPermission = "guarded"
	corpusProvider   = "claude"
)

func addChat(
	b *corpusBuilder,
	spec corpusChatSpec,
) (
	chat thread.ChatRecord,
) {
	id := b.id("chat")
	number := b.serials["chat"]
	chat = thread.ChatRecord{
		ID:                      id,
		Type:                    cmp.Or(spec.Type, thread.ChatTypeChat),
		WorkspaceID:             spec.Workspace.ID,
		OwnsWorkspace:           spec.OwnsWorkspace,
		Title:                   fmt.Sprintf("%s %d", b.pick([]string{"Refactor", "Fix", "Explore", "Review", "Plan"}), number),
		TitleLocked:             number%2 == 0,
		CreatedAt:               b.clock(),
		RepoID:                  spec.Workspace.RepoID,
		Model:                   corpusModel,
		Effort:                  corpusEffort,
		PermissionLevel:         corpusPermission,
		PermissionLevelExplicit: number%3 == 0,
		Surface:                 spec.Surface,
		ProviderID:              cmp.Or(spec.Provider, corpusProvider),
	}
	order := b.order(spec.ParentID)
	b.world.chats = append(b.world.chats, corpusChat{ChatRecord: chat, ParentID: spec.ParentID, Order: order})
	b.treeFor(cmp.Or(spec.Tree, spec.Workspace.ProjectID)).Chats[id] = tree.Placement{
		ParentID: spec.ParentID,
		Order:    order,
	}
	addTranscript(b, chat, spec)
	return chat
}
