package double

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/fault"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/arrange"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
	"github.com/char2cs/crowbar/api/tests/flows/variant/desk"
	"github.com/char2cs/crowbar/api/tests/flows/variant/live"
	"github.com/char2cs/crowbar/api/tests/flows/variant/refuse"
	"github.com/char2cs/crowbar/api/tests/flows/variant/stage"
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

type StubEngine struct {
	Addr      string
	Stopped   bool
	HealthErr error
	StopErr   error
	Probes    int
}

func (e *StubEngine) PID() int {
	return 1
}

func (e *StubEngine) WaitHealthy(
	context.Context,
) error {
	e.Probes++
	if e.Probes > 1 {
		return e.HealthErr
	}
	return nil
}

func (e *StubEngine) Stop(
	context.Context,
) error {
	e.Stopped = true
	return e.StopErr
}

func (e *StubEngine) Address() string {
	return e.Addr
}

const (
	RouteEnable  = "enable:"
	RouteDisable = "disable:"
	RouteApprove = "approve:"
)

func ExtensionRoutePrefixes() []string {
	return []string{RouteEnable, RouteDisable, RouteApprove}
}

type LiveRig struct {
	T         *testing.T
	Scratch   string
	Fixtures  string
	Testdata  string
	Artifact  string
	Address   string
	Successor *LiveRig
	StartErr  error
	FailAfter int
	Health    error
	StopErr   error
	Refuse    bool
	Envelope  bool
	Mu        sync.Mutex
	Engines   []*StubEngine
	Specs     []engine.Spec
	Routes    []string
}

func (r *LiveRig) Start(
	_ context.Context,
	spec engine.Spec,
) (
	started fault.Engine,
	err error,
) {
	r.Mu.Lock()
	defer r.Mu.Unlock()
	r.Specs = append(r.Specs, spec)
	if r.StartErr != nil {
		return nil, r.StartErr
	}
	if r.FailAfter > 0 && len(r.Specs) > r.FailAfter {
		return nil, ErrBoom
	}
	require.NoError(r.T, os.WriteFile(spec.Home.LogPath(), []byte("engine log"), 0o600))
	stub := &StubEngine{Addr: r.Address, HealthErr: r.Health, StopErr: r.StopErr}
	if r.Successor != nil && len(r.Engines) > 0 {
		stub.Addr = r.Successor.Address
	}
	r.Engines = append(r.Engines, stub)
	started = stub
	return started, nil
}

func (r *LiveRig) Route(
	path string,
) {
	r.Mu.Lock()
	defer r.Mu.Unlock()
	r.Routes = append(r.Routes, path)
}

func (r *LiveRig) Pairings() []string {
	return slices.DeleteFunc(r.Seen(), func(route string) bool { return route != "pair" })
}

func (r *LiveRig) Seen() []string {
	r.Mu.Lock()
	defer r.Mu.Unlock()
	return append([]string(nil), r.Routes...)
}

func (r *LiveRig) ExtensionRoutes() []string {
	return slices.DeleteFunc(r.Seen(), func(route string) bool {
		return !slices.ContainsFunc(ExtensionRoutePrefixes(), func(prefix string) bool {
			return strings.HasPrefix(route, prefix)
		})
	})
}

func (r *LiveRig) Check(
	err error,
) {
	closed := websocket.IsCloseError(err, websocket.CloseAbnormalClosure, websocket.CloseGoingAway) ||
		errors.Is(err, syscall.EPIPE) || errors.Is(err, syscall.ECONNRESET) || errors.Is(err, net.ErrClosed)
	if err != nil && !closed {
		r.T.Errorf("stub server: %v", err)
	}
}

func (r *LiveRig) Reply(
	w http.ResponseWriter,
	body string,
) {
	_, err := w.Write([]byte(body))
	r.Check(err)
}

func (r *LiveRig) ServePair(
	w http.ResponseWriter,
	_ *http.Request,
) {
	r.Route("pair")
	r.Mu.Lock()
	refused := r.Refuse
	r.Mu.Unlock()
	if refused {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	r.Reply(w, `{"data":{"token":"tok","clientId":"cid"}}`)
}

func (r *LiveRig) ServeExtension(
	w http.ResponseWriter,
	req *http.Request,
) {
	r.Route(req.PathValue("verb") + ":" + req.PathValue("id"))
	if req.PathValue("id") == "broken" {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	r.Reply(w, `{"data":{}}`)
}

func (r *LiveRig) ServePermissions(
	w http.ResponseWriter,
	_ *http.Request,
) {
	r.Reply(w, `{"data":[{"extension":"workflow","capability":"mcp","state":"needs-approval"},{"extension":"workflow","capability":"secret","state":"approved"},{"extension":"forge","capability":"mcp","state":"needs-approval"}]}`)
}

func (r *LiveRig) ServeApproval(
	w http.ResponseWriter,
	req *http.Request,
) {
	var body map[string]string
	r.Check(json.NewDecoder(req.Body).Decode(&body))
	r.Route(RouteApprove + body["extension"] + ":" + body["grant"])
	r.Reply(w, `{"data":{}}`)
}

func (r *LiveRig) ServeSpace(
	w http.ResponseWriter,
	req *http.Request,
) {
	var body map[string]string
	r.Check(json.NewDecoder(req.Body).Decode(&body))
	r.Route("space:" + body["name"] + "=" + body["path"])
	if r.Envelope {
		r.Reply(w, `{"data":{"operation":{"projectId":"id-`+body["name"]+`"}}}`)
		return
	}
	r.Reply(w, `{"data":{"id":"id-`+body["name"]+`","name":"`+body["name"]+`","root":"`+body["path"]+`"}}`)
}

func (r *LiveRig) ServeThread(
	w http.ResponseWriter,
	req *http.Request,
) {
	var body map[string]string
	r.Check(json.NewDecoder(req.Body).Decode(&body))
	r.Route("thread:" + req.PathValue("space") + ":" + body["provider"] + ":" + body["id"])
	r.Reply(w, `{"data":{"id":"`+body["id"]+`"}}`)
}

func (r *LiveRig) ServeStream(
	w http.ResponseWriter,
	req *http.Request,
) {
	upgrader := websocket.Upgrader{}
	conn, err := upgrader.Upgrade(w, req, nil)
	if err != nil {
		return
	}
	defer func() { r.Check(conn.Close()) }()
	r.Check(conn.WriteJSON(map[string]string{"event": "ready"}))
	if r.Envelope {
		r.Check(conn.WriteJSON(map[string]string{"t": "entity", "kind": "project"}))
	}
	r.Drain(conn)
}

func (r *LiveRig) Drain(
	conn *websocket.Conn,
) {
	for {
		_, message, err := conn.ReadMessage()
		if err != nil {
			return
		}
		r.Route("stream:" + string(message))
	}
}

func (r *LiveRig) Serve() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /pair", r.ServePair)
	mux.HandleFunc("POST /spaces", r.ServeSpace)
	mux.HandleFunc("POST /spaces/{space}/threads", r.ServeThread)
	mux.HandleFunc("POST /ext/{id}/{verb}", r.ServeExtension)
	mux.HandleFunc("GET /permissions", r.ServePermissions)
	mux.HandleFunc("POST /permissions", r.ServeApproval)
	mux.HandleFunc("GET /stream", r.ServeStream)
	return mux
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

func (r *LiveRig) Config() live.Config {
	binary := filepath.Join(r.T.TempDir(), "crowbar")
	require.NoError(r.T, os.WriteFile(binary, []byte(CliScript), 0o700))
	return live.Config{
		Binary:    engine.Binary{Path: binary},
		Version:   engine.V1,
		Timeouts:  engine.DefaultTimeouts(),
		Scratch:   r.Scratch,
		Fixtures:  r.Fixtures,
		Testdata:  r.Testdata,
		Artifacts: engine.Artifacts{Dir: r.Artifact},
		Resolver:  binding.New(Tables()),
		Start:     r.Start,
		Launch:    NoLauncher,
	}
}

func (r *LiveRig) Leftovers() (
	names []string,
) {
	entries, err := os.ReadDir(r.Scratch)
	require.NoError(r.T, err)
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

func (r *LiveRig) Open(
	t *testing.T,
	job verdict.Job,
) stage.Session {
	t.Helper()
	session, err := live.NewLive(r.Config()).Open(context.Background(), job)
	require.NoError(t, err)
	return session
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
