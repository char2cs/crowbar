package invoke_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/invoke"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/thread"
)

func TestOwnerIsOwnedFolderElseFolderKey(t *testing.T) {
	tests := []struct {
		name string
		call invocation.Call
		want string
	}{
		{"owned folder wins", invocation.Call{OwnedFolder: "owned", FolderKey: "folder"}, "owned"},
		{"folder key fallback", invocation.Call{FolderKey: "folder"}, "folder"},
		{"neither", invocation.Call{}, ""},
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
		call invocation.Call
		want thread.Comment
	}{
		{
			"named provider",
			invocation.Call{OwnedFolder: "w", ThreadID: "chat-7", Origin: invocation.Origin{Kind: invocation.OriginAgent, Name: "codex"}},
			thread.Comment{Author: "codex", ProviderID: "codex", ChatID: "chat-7", Body: "hello"},
		},
		{
			"anonymous agent",
			invocation.Call{OwnedFolder: "w", ThreadID: "chat-8"},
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
