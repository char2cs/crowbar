package scenario_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

func TestIsPortReference(t *testing.T) {
	tests := []struct {
		name      string
		reference string
		wantName  string
		want      bool
	}{
		{name: "a port", reference: "port.access", wantName: "access", want: true},
		{name: "no name", reference: "port."},
		{name: "a nested name", reference: "port.a.b", wantName: "a.b"},
		{name: "another family", reference: "space.main.path", wantName: "space.main.path"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			name, found := scenario.IsPortReference(tc.reference)
			require.Equal(t, tc.want, found)
			require.Equal(t, tc.wantName, name)
		})
	}
	require.Equal(t, "port.access", scenario.PortReference("access"))
}

func TestParseCollectsPorts(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []string
	}{
		{name: "none", source: refHead + "when:\n  - get: {action: a}\nthen:\n  - get: {action: c}\n"},
		{name: "sorted and unique", source: refHead + `when:
  - post:
      action: a
      args: {address: "0.0.0.0:${port.zed}", other: "${port.access}"}
  - post:
      action: b
      args: {address: "127.0.0.1:${port.access}"}
then:
  - get: {action: c}
`, want: []string{"access", "zed"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			parsed, err := scenario.Parse([]byte(tc.source))
			require.NoError(t, err)
			require.Equal(t, tc.want, parsed.Ports)
		})
	}
}
