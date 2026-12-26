package session

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

const decorated = `{"data":{"entries":[{"targetId":"f1","surface":"row.subtitle","items":[{"data":{"segments":[{"text":"main"},{"text":"+2"}]}}]},{"targetId":"a","surface":"row.actions","items":[{"data":[{"Id":"x"}]}]},{"targetId":"f2","surface":"row.badges","items":[{"data":{"segments":[{"text":"+2"}]}}]}]}}`

func TestReadDecorations(t *testing.T) {
	held, err := ReadDecorations(context.Background(), sessionOn(t, spaceServer(decorated)), "s1")
	require.NoError(t, err)
	said, err := held.Saying("+2")
	require.NoError(t, err)
	require.Equal(t, []string{"f1"}, said)
	unsaid, err := held.Saying("+1")
	require.NoError(t, err)
	require.Empty(t, unsaid)
	require.True(t, held.Subtitled("f1"))
	require.False(t, held.Subtitled("f2"))
}

func TestReadDecorationsFailsOnABadStatus(t *testing.T) {
	_, err := ReadDecorations(context.Background(), sessionOn(t, statusHandler(http.StatusNotFound)), "s1")
	require.ErrorIs(t, err, ErrStatus)
}

func TestDecorationsRequest(t *testing.T) {
	require.Equal(t, "/v1/spaces/s1/decorations", DecorationsRequest("s1").Path)
}

func TestDecorationsSayingRefusesAnUnknownSubtitle(t *testing.T) {
	held, err := ReadDecorations(context.Background(), sessionOn(t, spaceServer(`{"data":{"entries":[{"targetId":"f1","surface":"row.subtitle","items":[{"data":[1]}]}]}}`)), "s1")
	require.NoError(t, err)
	_, err = held.Saying("+1")
	require.ErrorContains(t, err, "subtitle of f1")
}
