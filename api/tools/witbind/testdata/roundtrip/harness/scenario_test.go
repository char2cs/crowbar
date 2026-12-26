//go:build roundtrip

package harness_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	rtabi "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/abi"
	rttypes "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/types"
	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/harness"
)

func TestHostServeUnknownScenario(t *testing.T) {
	host := harness.New(t)
	assert.Equal(t,
		rtabi.Result[string, rttypes.Error]{Err: rttypes.ErrorNotFound{Value: "missing"}, Failed: true},
		harness.Serve(t, host, "missing"),
	)
}
