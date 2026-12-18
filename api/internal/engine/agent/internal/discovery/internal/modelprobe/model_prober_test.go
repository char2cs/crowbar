package modelprobe_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/modelprobe"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/modelshape"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/probecmd"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func codexFixture(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "codex_debug_models.json"))
	require.NoError(t, err)
	return string(raw)
}

func probe(
	t *testing.T,
	d *descriptor.Descriptor,
	output string,
) (
	[]modelshape.Model,
	error,
) {
	t.Helper()
	exec := &fakeExecutor{output: output}
	prober := modelprobe.NewModelProber(exec, realPaths(), nil)
	return prober.Probe(context.Background(), d, probecmd.ModelProbeOptions{Cwd: t.TempDir()})
}

func byID(found []modelshape.Model) (
	out map[string]modelshape.Model,
) {
	out = map[string]modelshape.Model{}
	for _, m := range found {
		out[m.ID] = m
	}
	return out
}

func TestProber_Probe_FiltersOrdersAndMapsARealCodexCapture(t *testing.T) {
	got, err := probe(t, loadDescriptor(t, "codex"), codexFixture(t))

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

	got, err := probe(t, d, reply)

	require.NoError(t, err)
	rows := byID(got)
	assert.False(t, rows["a"].Default)
	assert.True(t, rows["b"].Default)
}

func TestProber_Probe_RowsMissingIDOrLabelAreDropped(t *testing.T) {
	reply := `{"models":[{"slug":"a","display_name":"A","visibility":"list"},` +
		`{"display_name":"no id","visibility":"list"},{"slug":"c","visibility":"list"}]}`

	got, err := probe(t, loadDescriptor(t, "codex"), reply)

	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, "a", got[0].ID)
}

func TestProber_Probe_Errors(t *testing.T) {
	codex := loadDescriptor(t, "codex")
	cases := []struct {
		name   string
		d      *descriptor.Descriptor
		output string
		cwd    string
		want   error
	}{
		{"no descriptor", nil, "{}", "/", probecmd.ErrUnsupported},
		{"no discover block", loadDescriptor(t, "claude"), "{}", "/", probecmd.ErrUnsupported},
		{"malformed output", codex, "not json", "/", probecmd.ErrMalformedOutput},
		{"relative worktree", codex, "{}", "relative", probecmd.ErrInvalidWorkdir},
		{"missing worktree", codex, "{}", "/nonexistent-worktree", probecmd.ErrInvalidWorkdir},
		{"empty worktree", codex, "{}", "", probecmd.ErrInvalidWorkdir},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			prober := modelprobe.NewModelProber(&fakeExecutor{output: tc.output}, realPaths(), nil)

			_, err := prober.Probe(context.Background(), tc.d, probecmd.ModelProbeOptions{Cwd: tc.cwd})

			assert.ErrorIs(t, err, tc.want)
		})
	}
}

func TestProber_Probe_ACommandFailureIsReported(t *testing.T) {
	exec := &fakeExecutor{err: errors.New("boom")}
	prober := modelprobe.NewModelProber(exec, realPaths(), nil)

	_, err := prober.Probe(context.Background(), loadDescriptor(t, "codex"), probecmd.ModelProbeOptions{Cwd: t.TempDir()})

	assert.EqualError(t, err, "boom")
}

func TestProber_Probe_APICallMapsNestedRowsUnderTheirParent(t *testing.T) {
	reply := `{"providers":[{"slug":"alpha","authenticated":true,"models":["m1","m2"]},` +
		`{"slug":"beta","authenticated":false,"models":["m3"]}]}`
	exec := &fakeExecutor{output: reply}
	prober := modelprobe.NewModelProber(exec, realPaths(), nil)

	got, err := prober.Probe(context.Background(), loadDescriptor(t, "hermes"), probecmd.ModelProbeOptions{Cwd: t.TempDir()})

	require.NoError(t, err)
	ids := make([]string, len(got))
	for i, m := range got {
		ids[i] = m.ID
	}
	assert.Equal(t, []string{"alpha:m1", "alpha:m2"}, ids)
	assert.Equal(t, []string{"model.options"}, exec.calls)
}

func TestProber_Probe_APIFailureAndOversizeAreReported(t *testing.T) {
	hermes := loadDescriptor(t, "hermes")
	hermes.Model.Discover.MaxStdoutBytes = 4
	cases := []struct {
		name string
		exec *fakeExecutor
		want error
	}{
		{"call failure", &fakeExecutor{err: errors.New("offline")}, errors.New("offline")},
		{"oversize reply", &fakeExecutor{output: `{"providers":[]}`}, probecmd.ErrMalformedOutput},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			prober := modelprobe.NewModelProber(tc.exec, realPaths(), nil)

			_, err := prober.Probe(context.Background(), hermes, probecmd.ModelProbeOptions{Cwd: t.TempDir()})

			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.want.Error())
		})
	}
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
			got, err := probe(t, loadDescriptor(t, "hermes"), tc.reply)

			require.NoError(t, err)
			assert.Equal(t, tc.want, currentID(got))
		})
	}
}

func currentID(found []modelshape.Model) string {
	for _, m := range found {
		if m.Default {
			return m.ID
		}
	}
	return ""
}
