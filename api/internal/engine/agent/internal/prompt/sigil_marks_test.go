package prompt_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt"
)

const (
	sigilThread = "chat-1"
	sigilEscape = " "
	sigilImage  = "![screenshot.png](chats/chat-1/attachments/ab12-screenshot.png)"
)

func TestSigilMarksGuard(t *testing.T) {
	sigilChars := []string{"!"}
	cases := []struct {
		name   string
		chars  []string
		escape string
		text   string
		want   string
	}{
		{"an own attachment sent first is escaped", sigilChars, sigilEscape, sigilImage, sigilEscape + sigilImage},
		{"a typed shell command", sigilChars, sigilEscape, "!ls -la", "!ls -la"},
		{"a typed command before an attachment", sigilChars, sigilEscape, "!echo hi " + sigilImage, "!echo hi " + sigilImage},
		{"a bare sigil", sigilChars, sigilEscape, "!", "!"},
		{"a slash command", sigilChars, sigilEscape, "/compact", "/compact"},
		{"an external image", sigilChars, sigilEscape, "![shot](https://example.com/shot.png)", "![shot](https://example.com/shot.png)"},
		{"another thread's attachment", sigilChars, sigilEscape, "![shot](chats/other/attachments/ab12-shot.png)", "![shot](chats/other/attachments/ab12-shot.png)"},
		{"an attachment after text", sigilChars, sigilEscape, "look at " + sigilImage, "look at " + sigilImage},
		{"a file link without a sigil", sigilChars, sigilEscape, "[notes](chats/chat-1/attachments/ab12-notes.pdf)", "[notes](chats/chat-1/attachments/ab12-notes.pdf)"},
		{"empty text", sigilChars, sigilEscape, "", ""},
		{"a provider declaring no sigils", nil, "", sigilImage, sigilImage},
		{"an already escaped prompt", sigilChars, sigilEscape, sigilEscape + sigilImage, sigilEscape + sigilImage},
	}
	marks := prompt.NewSigilMarks()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, marks.Guard(tc.chars, tc.escape, sigilThread, tc.text))
		})
	}
}

func TestSigilMarksStrip(t *testing.T) {
	sigilChars := []string{"!"}
	cases := []struct {
		name   string
		chars  []string
		escape string
		text   string
		want   string
	}{
		{"what guard added", sigilChars, sigilEscape, sigilEscape + sigilImage, sigilImage},
		{"an unescaped attachment", sigilChars, sigilEscape, sigilImage, sigilImage},
		{"escaped plain text", sigilChars, sigilEscape, " hello world", " hello world"},
		{"an escaped typed command", sigilChars, sigilEscape, " !ls -la", " !ls -la"},
		{"an escaped file link", sigilChars, sigilEscape, " [notes](chats/chat-1/attachments/ab12-notes.pdf)", " [notes](chats/chat-1/attachments/ab12-notes.pdf)"},
		{"another thread's attachment", sigilChars, sigilEscape, " ![shot](chats/other/attachments/ab12-shot.png)", " ![shot](chats/other/attachments/ab12-shot.png)"},
		{"a doubled escape", sigilChars, sigilEscape, "  " + sigilImage, "  " + sigilImage},
		{"empty text", sigilChars, sigilEscape, "", ""},
		{"a provider declaring no sigils", nil, "", sigilEscape + sigilImage, sigilEscape + sigilImage},
	}
	marks := prompt.NewSigilMarks()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, marks.Strip(tc.chars, tc.escape, sigilThread, tc.text))
		})
	}
}
