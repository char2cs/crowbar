package toolmap_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/tool"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func TestParse_AToolCarriesTheLocationsItTouched(t *testing.T) {
	d := &descriptor.Descriptor{ID: "probe", Events: map[string]descriptor.EventSpec{
		descriptor.HookToolPre: {
			In:        descriptor.WireRef{"tool"},
			Locations: &descriptor.LocationsSpec{Items: "locs", Path: "file", Line: "line"},
		},
	}}
	d.Runtime.Hooks.Format = "json"

	ev, err := parse(d, descriptor.HookToolPre, []byte(`{"locs":[{"file":"a.go","line":7},{"file":""},{"file":"b.go"}]}`))

	require.NoError(t, err)
	assert.Equal(t, []tool.Location{{Path: "a.go", Line: 7}, {Path: "b.go"}}, ev.Tool.Locations)
}
