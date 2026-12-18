package double

import (
	"context"
	"errors"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/arrange"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
	"github.com/char2cs/crowbar/api/tests/flows/variant/desk"
	"github.com/char2cs/crowbar/api/tests/flows/variant/refuse"
	"github.com/char2cs/crowbar/api/tests/flows/variant/verdict"
)

const CliScript = `#!/bin/sh
case "$1" in
  pair) echo "Pairing code 424242" ;;
  ext)
    echo "$@" >> "$HOME/ext.log"
    if [ "$3" = broken ]; then exit 3; fi ;;
esac
`

const (
	RouteEnable  = "enable:"
	RouteDisable = "disable:"
	RouteApprove = "approve:"
)

func ExtensionRoutePrefixes() []string {
	return []string{RouteEnable, RouteDisable, RouteApprove}
}

func Tables() map[engine.APIVersion]binding.Table {
	table := binding.Table{
		refuse.ActionPairRedeem:        {Method: "POST", Path: "/pair"},
		refuse.ActionSpaceCreate:       {Method: "POST", Path: "/spaces"},
		refuse.ActionThreadCreate:      {Method: "POST", Path: "/spaces/{projectId}/threads"},
		refuse.ActionStreamOpen:        {Method: "GET", Path: "/stream"},
		refuse.ActionExtensionDisable:  {Method: "POST", Path: "/ext/{id}/disable"},
		refuse.ActionExtensionEnable:   {Method: "POST", Path: "/ext/{id}/enable"},
		refuse.ActionExtensionCrash:    {Method: "POST", Path: "/ext/{id}/crash"},
		refuse.ActionPermissionList:    {Method: "GET", Path: "/permissions"},
		refuse.ActionPermissionApprove: {Method: "POST", Path: "/permissions"},
	}
	return map[engine.APIVersion]binding.Table{engine.V1: table}
}

func NewLiveRig(
	t *testing.T,
) (
	rig *LiveRig,
) {
	t.Helper()
	root := t.TempDir()
	rig = &LiveRig{
		T:        t,
		Scratch:  filepath.Join(root, "scratch"),
		Fixtures: filepath.Join(root, "fixtures"),
		Testdata: filepath.Join(root, "testdata"),
		Artifact: filepath.Join(root, "artifacts"),
	}
	require.NoError(t, os.MkdirAll(rig.Scratch, 0o700))
	require.NoError(t, os.MkdirAll(filepath.Join(rig.Fixtures, "spaces", "main"), 0o700))
	require.NoError(t, os.MkdirAll(filepath.Join(rig.Fixtures, "providers"), 0o700))
	for _, name := range []string{"scripted", "hang"} {
		require.NoError(t, os.WriteFile(filepath.Join(rig.Fixtures, "providers", name+".yaml"), []byte("steps: []\n"), 0o600))
	}
	server := httptest.NewServer(rig.Serve())
	t.Cleanup(server.Close)
	rig.Address = server.URL
	return rig
}

func LiveJob(
	surface kind.Surface,
	name condition.Variant,
	given ...arrange.Fixture,
) verdict.Job {
	return verdict.Job{
		Case:       verdict.Case{ID: "UF-THR-03", Surface: surface, Variant: name},
		Scenario:   scenario.Scenario{ID: "UF-THR-03", Given: given},
		Repetition: 1,
	}
}

func NoLauncher(
	context.Context,
	string,
	engine.Home,
) (
	desk.Shell,
	func(context.Context) error,
	error,
) {
	return desk.Shell{}, nil, errors.Join(verdict.ErrSkipped, desk.ErrNoShell)
}
