package main

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

func TestPaintComposer(t *testing.T) {
	tests := []struct {
		name     string
		composer script.Composer
		want     string
	}{
		{name: "empty box", want: "❯ "},
		{name: "draft with the cursor after it", composer: script.Composer{Draft: "half"}, want: "❯ half"},
		{name: "draft behind the cursor", composer: script.Composer{Draft: "half", CaretHome: true}, want: "❯ half\x1b[4D"},
		{name: "faint suggestion", composer: script.Composer{Ghost: "run"}, want: "❯ \x1b[2mrun\x1b[0m\x1b[3D"},
		{name: "wide draft behind the cursor", composer: script.Composer{Draft: "日本", CaretHome: true}, want: "❯ 日本\x1b[4D"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var out strings.Builder
			paintComposer(NewScreen(&out), tc.composer)
			require.Equal(t, tc.want, out.String())
		})
	}
}
