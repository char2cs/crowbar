package tool

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
)

const anonymousAgent = "agent"

func ownerOf(call invocation.Call) string {
	if call.OwnedFolder != "" {
		return call.OwnedFolder
	}
	return call.FolderKey
}

func commentBy(
	call invocation.Call,
	body string,
) Comment {
	author := anonymousAgent
	if call.Origin.Name != "" {
		author = call.Origin.Name
	}
	return Comment{
		Author:     author,
		ProviderID: call.Origin.Name,
		ChatID:     call.ThreadID,
		Body:       body,
	}
}
