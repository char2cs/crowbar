package invoke

import (
	"github.com/char2cs/crowbar/extensions/git/internal/tool/thread"
	"github.com/char2cs/crowbar/extensions/guest/invocation"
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
