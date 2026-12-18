package invoke_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/invoke"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/thread"
)

func TestOwnerIsOwnedFolderElseFolderKey(t *testing.T) {
	tests := []struct {
		name string
		call guest.Call
		want string
	}{
		{"owned folder wins", guest.Call{OwnedFolder: "owned", FolderKey: "folder"}, "owned"},
		{"folder key fallback", guest.Call{FolderKey: "folder"}, "folder"},
		{"neither", guest.Call{}, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			built := newRig()
			_, err := built.router.Tool(invoke.NameList, tc.call, `{}`)
			equal(t, nil, err)
			equal(t, tc.want, built.threads.owner)
		})
	}
}

func TestCommentIsAuthoredByTheCallingAgent(t *testing.T) {
	tests := []struct {
		name string
		call guest.Call
		want thread.Comment
	}{
		{
			"named provider",
			guest.Call{OwnedFolder: "w", ThreadID: "chat-7", Origin: guest.Origin{Kind: guest.OriginAgent, Name: "codex"}},
			thread.Comment{Author: "codex", ProviderID: "codex", ChatID: "chat-7", Body: "hello"},
		},
		{
			"anonymous agent",
			guest.Call{OwnedFolder: "w", ThreadID: "chat-8"},
			thread.Comment{Author: "agent", ChatID: "chat-8", Body: "hello"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			built := newRig()
			_, err := built.router.Tool(invoke.NameReply, tc.call, `{"threadId":"t1","body":"hello"}`)
			equal(t, nil, err)
			equal(t, []thread.Comment{tc.want}, built.threads.replied)
		})
	}
}
