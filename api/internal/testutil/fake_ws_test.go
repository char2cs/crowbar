package testutil

import (
	"context"
	"net/http"
	"testing"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func dialTicket(
	t *testing.T,
	f *FakeWS,
	ticket string,
) (
	conn *websocket.Conn,
	status int,
	err error,
) {
	t.Helper()
	conn, resp, err := websocket.DefaultDialer.DialContext(context.Background(), f.URL(ticket), nil)
	if resp == nil {
		return conn, 0, err
	}
	assert.NoError(t, resp.Body.Close())
	return conn, resp.StatusCode, err
}

func TestFakeWS_FreshTicketIsAccepted(t *testing.T) {
	f := NewFakeWS(t)

	_, _, err := dialTicket(t, f, f.NewTicket())

	require.NoError(t, err)
	<-f.Accepted
}

func TestFakeWS_RedeemedTicketIsRejected(t *testing.T) {
	f := NewFakeWS(t)
	ticket := f.NewTicket()
	_, _, err := dialTicket(t, f, ticket)
	require.NoError(t, err)

	_, status, err := dialTicket(t, f, ticket)

	require.Error(t, err)
	assert.Equal(t, http.StatusUnauthorized, status)
}

func TestFakeWS_Frames(t *testing.T) {
	f := NewFakeWS(t)
	conn, _, err := dialTicket(t, f, f.NewTicket())
	require.NoError(t, err)
	<-f.Accepted

	require.NoError(t, conn.WriteMessage(websocket.TextMessage, []byte("up")))
	assert.Equal(t, "up", string(<-f.Frames))

	require.NoError(t, f.Send([]byte("down")))
	_, got, err := conn.ReadMessage()
	require.NoError(t, err)
	assert.Equal(t, "down", string(got))

	f.Drop()
	_, _, err = conn.ReadMessage()
	assert.Error(t, err)
}

func TestFakeWS_SendBeforeConnectFails(t *testing.T) {
	f := NewFakeWS(t)

	assert.ErrorIs(t, f.Send([]byte("x")), websocket.ErrCloseSent)
}
