package main

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/session"
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/terminal"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/utter"
)

func TestPaintComposer(t *testing.T) {
	tests := []struct {
		name  string
		ghost string
		draft utter.Draft
		want  string
	}{
		{name: "empty box", want: "\r\x1b[2K❯\u00a0"},
		{name: "draft with the cursor after it", draft: utter.Draft{Text: "half"}, want: "\r\x1b[2K❯\u00a0half"},
		{name: "draft behind the cursor", draft: utter.Draft{Text: "half", CaretHome: true}, want: "\r\x1b[2K❯\u00a0half\x1b[4D"},
		{name: "faint suggestion", ghost: "run", want: "\r\x1b[2K❯\u00a0\x1b[2mrun\x1b[0m\x1b[3D"},
		{name: "a draft hides the suggestion", ghost: "run", draft: utter.Draft{Text: "half"}, want: "\r\x1b[2K❯\u00a0half"},
		{name: "wide draft behind the cursor", draft: utter.Draft{Text: "日本", CaretHome: true}, want: "\r\x1b[2K❯\u00a0日本\x1b[4D"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var out strings.Builder
			terminal.PaintComposer(terminal.NewScreen(&out), tc.ghost, tc.draft)
			require.Equal(t, tc.want, out.String())
		})
	}
}

func TestRepaint(t *testing.T) {
	tests := []struct {
		name    string
		typing  *script.Composer
		drafted utter.Draft
		want    string
	}{
		{name: "no composer paints nothing"},
		{name: "the box is empty again", typing: &script.Composer{}, want: "\r\x1b[2K❯\u00a0"},
		{name: "the suggestion stays", typing: &script.Composer{Ghost: "run"}, want: "\r\x1b[2K❯\u00a0\x1b[2mrun\x1b[0m\x1b[3D"},
		{name: "a draft the user left stays", typing: &script.Composer{}, drafted: utter.Draft{Text: "half"}, want: "\r\x1b[2K❯\u00a0half"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var out strings.Builder
			repaint(terminal.NewScreen(&out), Launch{Session: &session.Session{Drafted: tc.drafted}, Typing: tc.typing})
			require.Equal(t, tc.want, out.String())
		})
	}
}
