package browser_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/browser"
)

type desktop struct {
	onSend func(request []byte)
}

func (d *desktop) Send(frame []byte) error {
	if d.onSend != nil {
		d.onSend(frame)
	}
	return nil
}

func TestNew_CallWithoutADesktopIsAClearError(t *testing.T) {
	_, err := browser.New().Call(context.Background(), "chat1", "open", "", nil)
	require.ErrorIs(t, err, browser.ErrNoDesktop)
}

func TestNew_CallIsAnsweredByTheAttachedDesktop(t *testing.T) {
	bridge := browser.New()
	var session browser.Session
	peer := &desktop{onSend: func(frame []byte) {
		var request struct {
			ID string `json:"id"`
		}
		require.NoError(t, json.Unmarshal(frame, &request))
		session.Receive([]byte(`{"type":"response","id":"` + request.ID + `","ok":true,"result":{"tab":"t1"}}`))
	}}
	session = bridge.Attach(peer)

	out, err := bridge.Call(context.Background(), "chat1", "open", "", nil)
	require.NoError(t, err)
	require.JSONEq(t, `{"tab":"t1"}`, string(out))
}
