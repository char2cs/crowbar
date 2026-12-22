package thread

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/budget/internal/session"
)

func TestShowTimesTheFirstFrameAndWaitsForTheWorktree(t *testing.T) {
	seen := make(chan sighting, 1)
	made := ""
	open := &fakeSession{answer: func(
		request binding.Request,
	) string {
		switch request.Path {
		case "/v1/spaces/s1/threads":
			var body struct {
				ID string `json:"id"`
			}
			require.NoError(t, json.Unmarshal(request.Body, &body))
			made = body.ID
			seen <- sighting{thread: made, state: pending, at: time.Now()}
			return `{}`
		case "/v1/spaces/s1/tree":
			return `{"folders":[{"id":"w","forThread":"` + made + `","path":"/wt","state":{"kind":"ready"}}]}`
		}
		return `{"entries":[{"targetId":"w","surface":"row.subtitle"}]}`
	}}
	elapsed, err := sceneOn(open, session.Provider{}).show(context.Background(), seen, "b")
	require.NoError(t, err)
	require.Positive(t, elapsed)
	require.Equal(t, "GET /v1/spaces/s1/decorations", open.asked[len(open.asked)-1])
}
