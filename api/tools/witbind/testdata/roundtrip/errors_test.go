//go:build roundtrip

package roundtrip

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	rtabi "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/abi"
	rttypes "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/types"
)

func onEventWant(id string) rtabi.Result[rtabi.Unit, rttypes.Error] {
	failure, found := ErrorFor(id)
	if !found {
		return rtabi.Result[rtabi.Unit, rttypes.Error]{}
	}
	return rtabi.Result[rtabi.Unit, rttypes.Error]{Err: failure, Failed: true}
}

func TestErrorsRoundTrip(t *testing.T) {
	requireScenario(t, "errors")
}

func TestErrorsOnEventRoundTrip(t *testing.T) {
	host := newHost(t)
	for _, id := range append([]string{"ok"}, ErrorIDs()...) {
		t.Run(id, func(t *testing.T) {
			got, err := host.Guest.OnEvent(context.Background(), id, "event", `{"p":1}`, FullContext())
			require.NoError(t, err)
			assert.Equal(t, onEventWant(id), got)
		})
	}
}

func TestErrorForUnknown(t *testing.T) {
	_, found := ErrorFor("missing")
	assert.False(t, found)
}
