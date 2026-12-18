package utter_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script/contract"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/utter"

	"github.com/stretchr/testify/require"
)

func TestTextDefaults(t *testing.T) {
	off := false
	tests := []struct {
		name         string
		text         utter.Text
		wantStreams  bool
		wantComplete bool
		wantErr      error
	}{
		{name: "defaults", text: utter.Text{Text: "a"}, wantStreams: true, wantComplete: true},
		{name: "no stream", text: utter.Text{Text: "a", Stream: &off}, wantComplete: true},
		{name: "live only", text: utter.Text{Text: "a", Complete: &off}, wantStreams: true},
		{name: "empty", text: utter.Text{}, wantStreams: true, wantComplete: true, wantErr: contract.ErrMissingField},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.wantStreams, tc.text.Streams())
			require.Equal(t, tc.wantComplete, tc.text.Completes())
			require.ErrorIs(t, tc.text.Validate(), tc.wantErr)
		})
	}
}
