package space_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPutEmojiAnswers(t *testing.T) {
	tests := []struct {
		name        string
		path        string
		body        string
		notEmoji    bool
		wantStatus  int
		wantEmoji   string
		wantRemoved int
	}{
		{name: "stores a trimmed emoji and drops the image", path: "/spaces/s1/icon/emoji", body: `{"emoji":" x "}`, wantStatus: http.StatusNoContent, wantEmoji: "x", wantRemoved: 1},
		{name: "empty emoji", path: "/spaces/s1/icon/emoji", body: `{"emoji":""}`, wantStatus: http.StatusBadRequest},
		{name: "missing emoji", path: "/spaces/s1/icon/emoji", body: `{}`, wantStatus: http.StatusBadRequest},
		{name: "malformed body", path: "/spaces/s1/icon/emoji", body: `{`, wantStatus: http.StatusBadRequest},
		{name: "not a single emoji", path: "/spaces/s1/icon/emoji", body: `{"emoji":"abc"}`, notEmoji: true, wantStatus: http.StatusBadRequest},
		{name: "unknown space", path: "/spaces/nope/icon/emoji", body: `{"emoji":"x"}`, wantStatus: http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t, seeded("s1")...)
			f.pictures.notEmoji = tt.notEmoji

			rec := f.serve(t, http.MethodPut, tt.path, tt.body)

			require.Equal(t, tt.wantStatus, rec.Code)
			require.Equal(t, tt.wantEmoji, f.world.spaces[0].Icon.Emoji)
			require.Len(t, f.pictures.removed, tt.wantRemoved)
		})
	}
}
