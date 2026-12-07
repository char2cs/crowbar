//go:build roundtrip

package roundtrip

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings"
)

func onEventWant(id string) bindings.Result[bindings.Unit, bindings.Error] {
	failure, found := ErrorFor(id)
	if !found {
		return bindings.Result[bindings.Unit, bindings.Error]{}
	}
	return bindings.Result[bindings.Unit, bindings.Error]{Err: failure, Failed: true}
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
