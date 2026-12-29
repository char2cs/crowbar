package terminal

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/utter"
)

func TestComposerFrame(t *testing.T) {
	const erased = "\x1b[2B\r\x1b[2K\x1b[A\x1b[2K\x1b[A\r\x1b[2K❯\u00a0"
	const below = "\r\n────────\r\n  busy\x1b[2A\r"
	tests := []struct {
		name  string
		ghost string
		draft utter.Draft
		want  string
	}{
		{name: "empty box", want: erased + below + "\x1b[2C"},
		{name: "draft with the cursor after it", draft: utter.Draft{Text: "half"}, want: erased + "half" + below + "\x1b[6C"},
		{name: "draft behind the cursor", draft: utter.Draft{Text: "half", CaretHome: true}, want: erased + "half" + below + "\x1b[2C"},
		{name: "faint suggestion", ghost: "run", want: erased + "\x1b[2mrun\x1b[0m" + below + "\x1b[2C"},
		{name: "a draft hides the suggestion", ghost: "run", draft: utter.Draft{Text: "half"}, want: erased + "half" + below + "\x1b[6C"},
		{name: "wide draft", draft: utter.Draft{Text: "日本"}, want: erased + "日本" + below + "\x1b[6C"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, composerFrame(tc.ghost, tc.draft, "busy"))
		})
	}
}
