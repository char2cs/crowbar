package composer_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/typed/internal/composer"
)

func TestWrite(t *testing.T) {
	d, err := descriptor.New("").Get(t.Context(), "claude", nil)
	require.NoError(t, err)
	cases := []struct {
		name   string
		text   string
		want   string
		wantOK bool
	}{
		{name: "plain text is pasted and submitted", text: "hello", want: "\x1b[200~hello\x1b[201~\r", wantOK: true},
		{name: "a newline stays part of the paste", text: "a\nb", want: "\x1b[200~a\nb\x1b[201~\r", wantOK: true},
		{name: "a control character cannot be typed", text: "a\x03b"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := composer.Write(d, tc.text)

			assert.Equal(t, tc.wantOK, ok)
			assert.Equal(t, tc.want, string(got))
			assert.Equal(t, tc.wantOK, composer.CanType(d, tc.text))
		})
	}
}
