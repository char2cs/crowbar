//go:build roundtrip

package fixture_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/fixture"
	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/harness"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	rtabi "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/abi"
	rttypes "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/types"
)

func onEventWant(id string) rtabi.Result[rtabi.Unit, rttypes.Error] {
	failure, found := fixture.ErrorFor(id)
	if !found {
		return rtabi.Result[rtabi.Unit, rttypes.Error]{}
	}
	return rtabi.Result[rtabi.Unit, rttypes.Error]{Err: failure, Failed: true}
}

func TestErrorsRoundTrip(t *testing.T) {
	harness.Require(t, "errors")
}

func TestErrorsOnEventRoundTrip(t *testing.T) {
	host := harness.New(t)
	for _, id := range append([]string{"ok"}, fixture.ErrorIDs()...) {
		t.Run(id, func(t *testing.T) {
			got, err := host.Guest.OnEvent(context.Background(), id, "event", `{"p":1}`, fixture.FullContext())
			require.NoError(t, err)
			assert.Equal(t, onEventWant(id), got)
		})
	}
}

func TestErrorForUnknown(t *testing.T) {
	_, found := fixture.ErrorFor("missing")
	assert.False(t, found)
}
