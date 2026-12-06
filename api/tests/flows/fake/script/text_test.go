package script_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

func TestTextDefaults(t *testing.T) {
	off := false
	tests := []struct {
		name         string
		text         script.Text
		wantStreams  bool
		wantComplete bool
		wantErr      error
	}{
		{name: "defaults", text: script.Text{Text: "a"}, wantStreams: true, wantComplete: true},
		{name: "no stream", text: script.Text{Text: "a", Stream: &off}, wantComplete: true},
		{name: "live only", text: script.Text{Text: "a", Complete: &off}, wantStreams: true},
		{name: "empty", text: script.Text{}, wantStreams: true, wantComplete: true, wantErr: script.ErrMissingField},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.wantStreams, tc.text.Streams())
			require.Equal(t, tc.wantComplete, tc.text.Completes())
			require.ErrorIs(t, tc.text.Validate(), tc.wantErr)
		})
	}
}
