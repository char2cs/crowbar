package modellist_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/modelprobe"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/modelshape"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"
)

func TestProber_Probe_FiltersOrdersAndMapsARealCodexCapture(t *testing.T) {
	got, err := probeModels(t, loadDescriptor(t, "codex"), codexFixture(t))

	require.NoError(t, err)
	ids := make([]string, len(got))
	for i, m := range got {
		ids[i] = m.ID
	}
	assert.Equal(t, []string{"gpt-6-astra", "gpt-5.6-sol", "gpt-5.6-terra", "gpt-5.6-luna", "gpt-5.5"}, ids)
	rows := byID(got)
	assert.NotContains(t, rows, "gpt-reserve")
	assert.NotContains(t, rows, "codex-auto-review")
	astra := rows["gpt-6-astra"]
	assert.Equal(t, "GPT-6-Astra", astra.Label)
	assert.Equal(t, "low", astra.DefaultEffort)
	assert.Equal(t, []string{"low", "medium", "high", "xhigh", "max", "ultra"}, astra.Efforts)
	assert.Equal(t, []string{"low", "medium", "high", "xhigh", "max"}, rows["gpt-5.6-luna"].Efforts)
	for _, m := range got {
		assert.False(t, m.Default, m.ID)
	}
}

func TestProber_Probe_DefaultWhenFlagsTheStatedRow(t *testing.T) {
	d := loadDescriptor(t, "codex")
	defaultWhen := *d.Model.Discover.KeepWhen
	defaultWhen.Field = "isDefault"
	defaultWhen.Equals = true
	d.Model.Discover.DefaultWhen = &defaultWhen
	d.Model.Discover.KeepWhen = nil
	d.Model.Discover.OrderBy = ""
	reply := `{"models":[{"slug":"a","display_name":"A","isDefault":false},` +
		`{"slug":"b","display_name":"B","isDefault":true}]}`

	got, err := probeModels(t, d, reply)

	require.NoError(t, err)
	rows := byID(got)
	assert.False(t, rows["a"].Default)
	assert.True(t, rows["b"].Default)
}

func TestProber_Probe_RowsMissingIDOrLabelAreDropped(t *testing.T) {
	reply := `{"models":[{"slug":"a","display_name":"A","visibility":"list"},` +
		`{"display_name":"no id","visibility":"list"},{"slug":"c","visibility":"list"}]}`

	got, err := probeModels(t, loadDescriptor(t, "codex"), reply)

	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, "a", got[0].ID)
}

func TestProber_Probe_APICallMapsNestedRowsUnderTheirParent(t *testing.T) {
	reply := `{"providers":[{"slug":"alpha","authenticated":true,"models":["m1","m2"]},` +
		`{"slug":"beta","authenticated":false,"models":["m3"]}]}`
	exec := &fakeExecutor{output: reply}
	prober := modelprobe.NewProber(exec, realPaths(), nil)

	got, err := prober.Probe(context.Background(), loadDescriptor(t, "hermes"), spawn.ProbeOptions{Cwd: t.TempDir()})

	require.NoError(t, err)
	ids := make([]string, len(got))
	for i, m := range got {
		ids[i] = m.ID
	}
	assert.Equal(t, []string{"alpha:m1", "alpha:m2"}, ids)
	assert.Equal(t, []string{"model.options"}, exec.calls)
}

func TestProber_Probe_CurrentIDFlagsTheRepliesOwnSelection(t *testing.T) {
	group := `"providers":[{"slug":"alpha","authenticated":true,"models":["m1","m2"]}]`
	cases := []struct {
		name  string
		reply string
		want  string
	}{
		{"the composed id matching a row", `{"provider":"alpha","model":"m2",` + group + `}`, "alpha:m2"},
		{"a reply stating no selection", `{"provider":"","model":"",` + group + `}`, ""},
		{"a selection no row offers", `{"provider":"alpha","model":"gone",` + group + `}`, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := probeModels(t, loadDescriptor(t, "hermes"), tc.reply)

			require.NoError(t, err)
			assert.Equal(t, tc.want, currentID(got))
		})
	}
}

func currentID(found []modelshape.Shape) string {
	for _, m := range found {
		if m.Default {
			return m.ID
		}
	}
	return ""
}
