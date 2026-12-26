//go:build roundtrip

package fixture_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	rttypes "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/types"
	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/fixture"
)

func TestAllTonesAreDistinct(t *testing.T) {
	tones := fixture.AllTones()
	seen := map[rttypes.Tone]bool{}
	for _, tone := range tones {
		seen[tone] = true
	}
	assert.Len(t, tones, 6)
	assert.Len(t, seen, len(tones))
}
