package read_test

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/unpack"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/read"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

const (
	workflowFixture = "../../../manifest/testdata/workflow.yaml"
	drawing         = `<svg xmlns="http://www.w3.org/2000/svg"><path d="M1 1h1"/></svg>`
)

func workflowPack(
	t *testing.T,
) pack {
	t.Helper()
	raw, err := os.ReadFile(workflowFixture)
	require.NoError(t, err)
	files := map[string][]byte{"flows/new.md": []byte("new"), "flows/change.md": []byte("change")}
	for _, icon := range []string{"step", "log", "settings", "file"} {
		files["ui/icons/"+icon+".svg"] = []byte(drawing)
	}
	return pack{manifest: raw, files: files}
}

func TestReadSendsDrawingsAsText(t *testing.T) {
	offer, _, _, err := read.NewLoader(workflowPack(t)).Read(unpack.Result{ID: "workflow"})

	require.NoError(t, err)
	declared := offer.Entry.Contributions
	assert.Equal(t, drawing, declared.IDETabs[1].Icon)
	assert.Equal(t, drawing, declared.Commands[0].Icon)
	assert.Equal(t, "tree-structure", declared.IDETabs[0].Icon)
	assert.Equal(t, "tree-structure", declared.Flows[0].Badge.Icon)
	assert.Equal(t, "flows/new.md", declared.Flows[0].Instructions)
}

type refusedPackCase struct {
	name string
	file string
	body string
	key  string
}

func (tt refusedPackCase) run(
	t *testing.T,
) {
	held := workflowPack(t)
	held.files[tt.file] = []byte(tt.body)

	_, _, _, err := read.NewLoader(held).Read(unpack.Result{ID: "workflow"})

	var bad manifest.BadPackage
	require.ErrorAs(t, err, &bad)
	assert.Equal(t, tt.key, bad.Key)
}

func TestReadRefusesWhatThePackageHolds(t *testing.T) {
	tests := []refusedPackCase{
		{name: "instructions too long", file: "flows/change.md", body: strings.Repeat("x", 8<<10+1), key: "contributes.flows[1].instructions"},
		{name: "a tab drawing with a script", file: "ui/icons/step.svg", body: "<svg><script/></svg>", key: "ui/icons/step.svg"},
		{name: "a command drawing that is none", file: "ui/icons/file.svg", body: "file", key: "ui/icons/file.svg"},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func TestReadFailsWhenAFileOfThePackageIsGone(t *testing.T) {
	for _, missing := range []string{"flows/new.md", "ui/icons/step.svg"} {
		held := workflowPack(t)
		held.missing = missing

		_, _, _, err := read.NewLoader(held).Read(unpack.Result{ID: "workflow"})

		require.ErrorIs(t, err, errMissing, missing)
	}
}
