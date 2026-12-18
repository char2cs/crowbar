package variant_test

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/client/cli"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

type rig struct {
	mu         sync.Mutex
	journal    []string
	failOn     map[string]error
	status     int
	body       string
	result     cli.CLIResult
	paneText   string
	paneValue  string
	shellless  bool
	engineless bool
	root       string
	args       map[string]map[string]any
	stdin      string
	elements   []variant.Element
	late       int
	restarted  bool
	relaunched []variant.Element
	testdata   string
	hosts      map[string]variant.Host
	frames     map[string][]string
	feed       []client.Frame
	requests   []binding.Request
	sequence   []string
	replies    map[string]client.Response
	device     variant.Link
}

func newRig() *rig {
	return &rig{failOn: map[string]error{}, status: 200, body: `{"data":{}}`, args: map[string]map[string]any{}, replies: map[string]client.Response{"/space.list": {Status: 200, Body: []byte(`{"data":[{"id":"s1"}]}`)}}}
}

func (r *rig) record(
	op string,
) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.journal = append(r.journal, op)
	return r.failOn[op]
}

func (r *rig) ops() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.journal)
}

func (r *rig) Resolve(
	_ daemon.APIVersion,
	action string,
	args map[string]any,
) (
	binding.Request,
	error,
) {
	r.mu.Lock()
	r.args[action] = args
	r.mu.Unlock()
	return binding.Request{Method: "POST", Path: "/" + action}, r.record("resolve:" + action)
}

func (r *rig) Do(
	_ context.Context,
	request binding.Request,
) (
	client.Response,
	error,
) {
	r.mu.Lock()
	r.requests = append(r.requests, request)
	body := r.body
	queued := len(r.sequence) > 0
	if queued {
		body, r.sequence = r.sequence[0], r.sequence[1:]
	}
	reply, scripted := r.replies[request.Path]
	r.mu.Unlock()
	if scripted && !queued {
		return reply, r.record("do:" + request.Path)
	}
	return client.Response{Status: r.status, Body: []byte(body)}, r.record("do:" + request.Path)
}

func (r *rig) ReadUntil(
	_ context.Context,
	event string,
	_ time.Time,
) (
	frame client.Frame,
	err error,
) {
	r.mu.Lock()
	frame = client.Frame{Event: event}
	if queued := r.frames[event]; len(queued) > 0 {
		frame.Raw = []byte(queued[0])
		r.frames[event] = queued[1:]
	}
	r.mu.Unlock()
	return frame, r.record("read:" + event)
}

func (r *rig) Read(
	_ context.Context,
	_ time.Time,
) (
	frame client.Frame,
	err error,
) {
	r.mu.Lock()
	drained := len(r.feed) == 0
	if !drained {
		frame, r.feed = r.feed[0], r.feed[1:]
	}
	r.mu.Unlock()
	err = r.record("read:any")
	if drained {
		return client.Frame{}, errors.Join(client.ErrEventNotSeen, err)
	}
	return frame, err
}

func (r *rig) Subscribe(
	scope string,
) error {
	return r.record("subscribe:" + scope)
}

func (r *rig) Reopen(
	context.Context,
) error {
	return r.record("reopen")
}

func (r *rig) Run(
	_ context.Context,
	stdin string,
	args ...string,
) (
	cli.CLIResult,
	error,
) {
	r.mu.Lock()
	r.stdin = stdin
	r.mu.Unlock()
	return r.result, r.record("cli:" + strings.Join(args, " "))
}

func (r *rig) Inject(
	_ context.Context,
	fault scenario.Fault,
) error {
	return r.record("inject:" + fault.Kind + ":" + fault.On)
}

func (r *rig) WaitHealthy(
	context.Context,
) error {
	return r.record("healthy")
}

func (r *rig) Key(
	_ context.Context,
	chord string,
) error {
	return r.record("key:" + chord)
}

func (r *rig) Click(
	_ context.Context,
	target string,
	button string,
	count int,
) error {
	return r.record("click:" + target + ":" + button + ":" + strconv.Itoa(count))
}

func (r *rig) Drag(
	_ context.Context,
	from string,
	to string,
) error {
	return r.record("drag:" + from + ":" + to)
}

func (r *rig) SetText(
	_ context.Context,
	text string,
) error {
	return r.record("clipboard-text:" + text)
}

func (r *rig) SetImage(
	_ context.Context,
	path string,
) error {
	return r.record("clipboard-image:" + path)
}

func (r *rig) Activate(
	_ context.Context,
	path []string,
) error {
	return r.record("menu:" + strings.Join(path, ">"))
}

func (r *rig) Type(
	_ context.Context,
	text string,
) error {
	return r.record("type:" + text)
}

func (r *rig) Query(
	_ context.Context,
	label string,
) (
	string,
	error,
) {
	return r.paneText, r.record("query:" + label)
}

func (r *rig) Snapshot(
	context.Context,
) (
	elements []variant.Element,
	err error,
) {
	err = r.record("snapshot")
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.late > 0 {
		r.late--
		return nil, err
	}
	if r.restarted && r.relaunched != nil {
		return r.relaunched, err
	}
	return r.elements, err
}

func (r *rig) Eval(
	_ context.Context,
	label string,
	script string,
) (
	string,
	error,
) {
	return r.paneValue, r.record("eval:" + label + ":" + script)
}

func (r *rig) Advance(
	_ context.Context,
	by time.Duration,
) error {
	return r.record("advance:" + by.String())
}

func (r *rig) Settled(
	context.Context,
) error {
	return r.record("settled")
}

func (r *rig) Restart(
	context.Context,
) error {
	r.mu.Lock()
	r.restarted = true
	r.mu.Unlock()
	return r.record("restart")
}

func (r *rig) Disable(
	_ context.Context,
	extension string,
) error {
	return r.record("disable:" + extension)
}

func (r *rig) Enable(
	_ context.Context,
	extension string,
) error {
	return r.record("enable:" + extension)
}

func (r *rig) Approve(
	_ context.Context,
	extension string,
) error {
	return r.record("approve:" + extension)
}

func (r *rig) Crash(
	_ context.Context,
	extension string,
) error {
	return r.record("crash:" + extension)
}

func (r *rig) Uninstall(
	_ context.Context,
	extension string,
) error {
	return r.record("uninstall:" + extension)
}

func (r *rig) Install(
	_ context.Context,
	extension string,
) error {
	return r.record("install:" + extension)
}

func (r *rig) Close(
	context.Context,
) error {
	return r.record("close")
}

func (r *rig) Open(
	context.Context,
	variant.Job,
) (
	variant.Session,
	error,
) {
	if err := r.record("open"); err != nil {
		return variant.Session{}, err
	}
	shell := variant.Shell{Keys: r, Clicks: r, Drags: r, Menus: r, Paste: r, Panes: r, Clock: r, Restarter: r, Snapshots: r, Supervision: r}
	if r.shellless {
		shell = variant.Shell{}
	}
	var engineClock variant.Clock
	if !r.engineless {
		engineClock = r
	}
	return variant.Session{
		Engine:   engineClock,
		Version:  daemon.V1,
		Root:     r.root,
		Resolver: r,
		Scope:    variant.NewScope(r.testdata),
		Hosts:    r.hosts,
		Link:     r,
		Device:   r.device,
		Streams:  r,
		Commands: r,
		Faults:   r,
		Health:   r,
		Shell:    shell,
		Extensions: variant.Extensions{
			Toggler:     r,
			Crasher:     r,
			Reinstaller: r,
			Approver:    r,
		},
		Keep:  func() error { return r.record("keep") },
		Close: r.Close,
	}, nil
}

func jobOf(
	name scenario.Variant,
	when []scenario.Step,
	then []scenario.Check,
	given ...scenario.Fixture,
) variant.Job {
	return variant.Job{
		Case:     variant.Case{ID: "UF-THR-03", Surface: scenario.SurfaceShell, Variant: name},
		Scenario: scenario.Scenario{ID: "UF-THR-03", Given: given, When: when, Then: then},
	}
}

func post(
	action string,
) scenario.Step {
	return scenario.Step{Post: &scenario.Call{Action: action}}
}

func TestPlayerRunsWhenThenAndClosesTheSession(t *testing.T) {
	r := newRig()
	job := jobOf(scenario.VariantSteady, []scenario.Step{post("thread.create"), {WaitFor: &scenario.WaitFor{Event: "turn.finished", Deadline: time.Second}}}, []scenario.Check{{Stream: "turn.finished"}})
	require.NoError(t, variant.NewPlayer(daemon.V1, r).Execute(context.Background(), job))
	require.Equal(t, []string{
		"open", "resolve:thread.create", "do:/thread.create", "read:turn.finished", "read:turn.finished", "close",
	}, r.ops())
}

func TestPlayerFailureKeepsArtifactsAndStillCloses(t *testing.T) {
	r := newRig()
	r.failOn["do:/thread.create"] = errBoom
	err := variant.NewPlayer(daemon.V1, r).Execute(context.Background(), jobOf(scenario.VariantSteady, []scenario.Step{post("thread.create")}, []scenario.Check{{Stream: "x"}}))
	require.ErrorIs(t, err, errBoom)
	require.Equal(t, []string{"open", "resolve:thread.create", "do:/thread.create", "keep", "close"}, r.ops())
}

func TestPlayerReportsCloseFailureOfAPassingRun(t *testing.T) {
	r := newRig()
	r.failOn["close"] = errBoom
	err := variant.NewPlayer(daemon.V1, r).Execute(context.Background(), jobOf(scenario.VariantSteady, []scenario.Step{post("a")}, []scenario.Check{{Stream: "x"}}))
	require.ErrorIs(t, err, errBoom)
}

func TestPlayerOpenFailure(t *testing.T) {
	r := newRig()
	r.failOn["open"] = errBoom
	err := variant.NewPlayer(daemon.V1, r).Execute(context.Background(), jobOf(scenario.VariantSteady, []scenario.Step{post("a")}, nil))
	require.ErrorIs(t, err, errBoom)
	require.Equal(t, []string{"open"}, r.ops())
}

func TestPlayerSkipsExtensionVariantsOnTheBaseline(t *testing.T) {
	tests := []scenario.Variant{
		scenario.VariantExtOff,
		scenario.VariantExtOnAfterOff,
		scenario.VariantExtCrash,
		scenario.VariantExtReinstall,
	}
	for _, name := range tests {
		t.Run(string(name), func(t *testing.T) {
			r := newRig()
			err := variant.NewPlayer(daemon.V0, r).Execute(context.Background(), jobOf(name, []scenario.Step{post("a")}, []scenario.Check{{Stream: "x"}}))
			require.ErrorIs(t, err, variant.ErrSkipped)
			require.ErrorIs(t, err, variant.ErrNeedsExtensions)
			require.Empty(t, r.ops())
		})
	}
}

func TestPlayerRunsSteadyOnTheBaseline(t *testing.T) {
	r := newRig()
	err := variant.NewPlayer(daemon.V0, r).Execute(context.Background(), jobOf(scenario.VariantSteady, []scenario.Step{post("a")}, []scenario.Check{{Stream: "x"}}))
	require.NoError(t, err)
}

func TestPlayerSettleFailureStopsBeforeThen(t *testing.T) {
	r := newRig()
	r.failOn["healthy"] = errBoom
	job := jobOf(scenario.VariantExtCrash, []scenario.Step{post("a")}, []scenario.Check{{Stream: "x"}})
	require.ErrorIs(t, variant.NewPlayer(daemon.V1, r).Execute(context.Background(), job), errBoom)
	require.NotContains(t, r.ops(), "read:x")
}

func TestPlayerAppliesThePerVariantExpectation(t *testing.T) {
	expect := map[string]any{"status": 409, "variants": map[string]any{"engine-kill9-prompt": map[string]any{"status": 200}}}
	steps := []scenario.Step{{ID: "prompt", Post: &scenario.Call{Action: "a", Expect: expect}}}
	tests := []struct {
		name    string
		variant scenario.Variant
		wantErr error
	}{
		{name: "the override matches the answer", variant: "engine-kill9-prompt"},
		{name: "another variant keeps the base status", variant: scenario.VariantSteady, wantErr: variant.ErrUnexpected},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			job := jobOf(tc.variant, steps, []scenario.Check{{Stream: "x"}})
			err := variant.NewPlayer(daemon.V1, newRig()).Execute(context.Background(), job)
			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestPlayerAppliesThePerVersionExpectation(t *testing.T) {
	steps := []scenario.Step{{
		ID:   "create",
		Post: &scenario.Call{Action: "a", Expect: map[string]any{"status": 200}},
		Versions: map[daemon.APIVersion]scenario.StepVersion{
			daemon.V0: {Expect: map[string]any{"status": 201}},
		},
	}}
	tests := []struct {
		name    string
		version daemon.APIVersion
		wantErr error
	}{
		{name: "v0 expects the override status", version: daemon.V0, wantErr: variant.ErrUnexpected},
		{name: "v1 keeps the base status", version: daemon.V1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			job := jobOf(scenario.VariantSteady, steps, []scenario.Check{{Stream: "x"}})
			err := variant.NewPlayer(tc.version, newRig()).Execute(context.Background(), job)
			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}
