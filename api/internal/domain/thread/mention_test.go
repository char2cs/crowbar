package thread_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

func TestMentioned(t *testing.T) {
	cases := []struct {
		name string
		text string
		want []string
	}{
		{name: "one mention", text: "see [Ledger](chats/t-2) first", want: []string{"t-2"}},
		{name: "two side by side", text: "[A](chats/t2)[B](chats/t3)", want: []string{"t2", "t3"}},
		{name: "the same one twice", text: "[A](chats/t2) and [A](chats/t2)", want: []string{"t2"}},
		{name: "a name with escaped brackets", text: `[a \[b\] c](chats/t2)`, want: []string{"t2"}},
		{name: "a file of a thread", text: "[a](chats/t2/attachments/a.png)"},
		{name: "a picture", text: "![a](chats/t2)"},
		{name: "another link", text: "[a](https://example.com/chats/t2)"},
		{name: "typed brackets", text: `\[a\](chats/t2)`},
		{name: "in code", text: "`[a](chats/t2)`"},
		{name: "in a code block", text: "```md\n[a](chats/t2)\n```\nbut [b](chats/t3)", want: []string{"t3"}},
		{name: "in a code block left open", text: "```\n[a](chats/t2)"},
		{name: "no text"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, thread.Mentioned(tc.text))
		})
	}
}
