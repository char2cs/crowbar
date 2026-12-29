package composer_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/typed/internal/composer"
)

func TestPaste(t *testing.T) {
	d, err := descriptor.New("").Get(t.Context(), "claude", nil)
	require.NoError(t, err)
	cases := []struct {
		name   string
		text   string
		want   string
		wantOK bool
	}{
		{name: "plain text is pasted", text: "hello", want: "\x1b[200~hello\x1b[201~", wantOK: true},
		{name: "a newline stays part of the paste", text: "a\nb", want: "\x1b[200~a\nb\x1b[201~", wantOK: true},
		{name: "a control character cannot be typed", text: "a\x03b", want: "\x1b[200~a\x03b\x1b[201~"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, string(composer.Paste(tc.text)))
			assert.Equal(t, tc.wantOK, composer.CanType(d, tc.text))
		})
	}
	assert.Equal(t, "\r", string(composer.Submit(d)))
	assert.Empty(t, composer.Submit(&descriptor.Descriptor{}))
}

func TestLiteral(t *testing.T) {
	d, err := descriptor.New("").Get(t.Context(), "claude", nil)
	require.NoError(t, err)
	cases := []struct {
		name string
		text string
		want string
		ok   bool
	}{
		{"plain text", "hello", "hello", true},
		{"a shell sigil", "!ls", " !ls", true},
		{"an escaped shell sigil", " !ls", " !ls", true},
		{"a trailing backslash", "C:\\", "C:\\ ", true},
		{"a tab", "a\tb", "a\tb", true},
		{"a command", "/context", "/context\n", true},
		{"a command ending in a backslash", "/review C:\\", "/review C:\\ \n", true},
		{"a command on several lines", "/review one\ntwo", "", false},
		{"a command on several lines ending in a backslash", "/review one\ntwo\\", "", false},
		{"a command the paste would fold", "/review " + strings.Repeat("a", 800), "", false},
		{"a path on several lines", "/usr/bin/env\nis a path", "/usr/bin/env\nis a path", true},
		{"a mention last", "see @READ", "see @READ\n", true},
		{"a mention with words after it", "see @READ first", "see @READ first", true},
		{"a key", "a\x1b[201~b", "a\x1b[201~b", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := composer.Literal(d, tc.text)

			assert.Equal(t, tc.ok, ok)
			assert.Equal(t, tc.want, got)
		})
	}
	assert.False(t, composer.CanType(d, "a\tb"))
}
