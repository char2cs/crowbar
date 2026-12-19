package invoke

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/thread"
)

const anonymousAgent = "agent"

func OwnerOf(call invocation.Call) string {
	if call.OwnedFolder != "" {
		return call.OwnedFolder
	}
	return call.FolderKey
}

func CommentBy(
	call invocation.Call,
	body string,
) thread.Comment {
	author := anonymousAgent
	if call.Origin.Name != "" {
		author = call.Origin.Name
	}
	return thread.Comment{
		Author:     author,
		ProviderID: call.Origin.Name,
		ChatID:     call.ThreadID,
		Body:       body,
	}
}
