package core_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSetChatTitle_RenamesTheCallersThreadAsTheAgent(t *testing.T) {
	r := newCoreRig(nil)

	text, err := r.call("set_chat_title", `{"title":"  Fix Auth Bug  "}`)

	require.NoError(t, err)
	require.Equal(t, "Chat titled: Fix Auth Bug", text)
	require.Equal(t, []string{"self|Fix Auth Bug|agent"}, r.titles.renamed)
}

func TestSetChatTitle_Refused(t *testing.T) {
	tests := []struct {
		name string
		args string
		want string
	}{
		{name: "blank title", args: `{"title":"   "}`, want: "title must not be empty"},
		{name: "missing title", args: `{}`, want: "title must not be empty"},
		{name: "malformed", args: `{"title":3}`, want: "arguments are not valid"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newCoreRig(nil)

			_, err := r.call("set_chat_title", tc.args)

			require.ErrorContains(t, err, tc.want)
			require.Empty(t, r.titles.renamed)
		})
	}
}

func TestSetChatTitle_RenameFailure(t *testing.T) {
	r := newCoreRig(nil)
	r.titles.err = errors.New("store down")

	_, err := r.call("set_chat_title", `{"title":"A"}`)

	require.ErrorContains(t, err, "store down")
}
