package liverig

import (
	"context"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	domainstage "github.com/char2cs/crowbar/api/tests/flows/engine/stage"
	"github.com/char2cs/crowbar/api/tests/flows/fault/boot"
	"github.com/char2cs/crowbar/api/tests/flows/internal/testkit"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/starter"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/stubserver"
	"github.com/char2cs/crowbar/api/tests/flows/variant/live"
	"github.com/char2cs/crowbar/api/tests/flows/variant/stage"
	"github.com/char2cs/crowbar/api/tests/flows/variant/verdict"
)

const (
	dirPerm  = 0o700
	filePerm = 0o600
	execPerm = 0o700
)

const CliScript = "#!/bin/sh\n" + testkit.PathsBranch + `case "$1" in
  pair) echo "Pairing code 424242" ;;
  ext)
    echo "$@" >> "$HOME/ext.log"
    if [ "$3" = broken ]; then exit 3; fi ;;
esac
`

type LiveRig struct {
	stubserver.Server
	starter.Starter
	T         testing.TB
	Scratch   string
	Fixtures  string
	Testdata  string
	Artifact  string
	Successor *LiveRig
}

func NewLiveRig(
	tb testing.TB,
) (
	rig *LiveRig,
) {
	tb.Helper()
	root := tb.TempDir()
	rig = &LiveRig{
		T:        tb,
		Scratch:  filepath.Join(root, "scratch"),
		Fixtures: filepath.Join(root, "fixtures"),
		Testdata: filepath.Join(root, "testdata"),
		Artifact: filepath.Join(root, "artifacts"),
	}
	rig.Report = tb.Errorf
	rig.mkdirs(filepath.Join(rig.Scratch), filepath.Join(rig.Fixtures, "spaces", "main"), filepath.Join(rig.Fixtures, "providers"))
	for _, name := range []string{"scripted", "hang"} {
		rig.write(filepath.Join(rig.Fixtures, "providers", name+".yaml"), []byte("steps: []\n"), filePerm)
	}
	server := httptest.NewServer(rig.Serve())
	tb.Cleanup(server.Close)
	rig.Address = server.URL
	return rig
}

func (r *LiveRig) mkdirs(
	dirs ...string,
) {
	for _, dir := range dirs {
		if err := os.MkdirAll(dir, dirPerm); err != nil {
			r.T.Fatalf("live rig: %v", err)
		}
	}
}

func (r *LiveRig) write(
	path string,
	content []byte,
	perm os.FileMode,
) {
	if err := os.WriteFile(path, content, perm); err != nil {
		r.T.Fatalf("live rig: %v", err)
	}
}

func (r *LiveRig) Start(
	ctx context.Context,
	spec engine.Spec,
) (
	boot.Engine,
	error,
) {
	address := r.Address
	if r.Successor != nil && r.Started() > 0 {
		address = r.Successor.Address
	}
	return r.Starter.Start(ctx, spec, address)
}

func (r *LiveRig) Config() live.Config {
	binary := filepath.Join(r.T.TempDir(), "crowbar")
	r.write(binary, []byte(CliScript), execPerm)
	return live.Config{
		Binary:    daemon.Binary{Path: binary},
		Version:   daemon.V1,
		Timeouts:  engine.DefaultTimeouts(),
		Scratch:   r.Scratch,
		Fixtures:  r.Fixtures,
		Testdata:  r.Testdata,
		Artifacts: domainstage.Artifacts{Dir: r.Artifact},
		Resolver:  binding.New(Tables()),
		Start:     r.Start,
		Launch:    NoLauncher,
	}
}

func (r *LiveRig) Leftovers() (
	names []string,
) {
	entries, err := os.ReadDir(r.Scratch)
	if err != nil {
		r.T.Fatalf("live rig: %v", err)
	}
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

func (r *LiveRig) Open(
	tb testing.TB,
	job verdict.Job,
) stage.Session {
	tb.Helper()
	session, err := live.NewLive(r.Config()).Open(context.Background(), job)
	if err != nil {
		tb.Fatalf("live rig: open: %v", err)
	}
	return session
}
