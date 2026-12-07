package browser_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestReceive_MalformedFramesAreDropped(t *testing.T) {
	tests := []struct {
		name string
		raw  string
	}{
		{name: "not json", raw: `not json`},
		{name: "tabs without ids or threads", raw: `{"type":"tabs","tabs":[{"id":"","chatId":"x"},{"id":"a"},7]}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			bridge := newBridge()
			attached, _ := attach(bridge)

			attached.Receive([]byte(tc.raw))
			require.JSONEq(t, `[]`, string(bridge.Tabs("x")))
		})
	}
}
