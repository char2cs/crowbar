package substrate_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

func TestHookParser_ARawEventThatIsNotJSONIsRefused(t *testing.T) {
	_, hooks := claudeHooks(t)

	_, err := hooks.Parser.ParseHook("session_start", []byte("not json"), model.ChannelAPI)

	require.Error(t, err)
}
