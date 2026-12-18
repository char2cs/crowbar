package double

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/arrange"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/invoke"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/script"
	"github.com/char2cs/crowbar/api/tests/flows/variant/desk"
	"github.com/char2cs/crowbar/api/tests/flows/variant/endpoint"
	"github.com/char2cs/crowbar/api/tests/flows/variant/ledger"
	"github.com/char2cs/crowbar/api/tests/flows/variant/observe"
	"github.com/char2cs/crowbar/api/tests/flows/variant/operator"
	"github.com/char2cs/crowbar/api/tests/flows/variant/stage"
	"github.com/char2cs/crowbar/api/tests/flows/variant/verdict"
)

type Rig struct {
	Mu         sync.Mutex
	Journal    []string
	FailOn     map[string]error
	Status     int
	Body       string
	Result     client.CLIResult
	PaneText   string
	PaneValue  string
	Shellless  bool
	Engineless bool
	Root       string
	Args       map[string]map[string]any
	Stdin      string
	Elements   []observe.Element
	Late       int
	Restarted  bool
	Relaunched []observe.Element
	Testdata   string
	Hosts      map[string]endpoint.Host
	Frames     map[string][]string
	Feed       []client.Frame
	Requests   []binding.Request
	Sequence   []string
	Replies    map[string]client.Response
	Device     endpoint.Link
}

func NewRig() *Rig {
	return &Rig{FailOn: map[string]error{}, Status: 200, Body: `{"data":{}}`, Args: map[string]map[string]any{}, Replies: map[string]client.Response{"/space.list": {Status: 200, Body: []byte(`{"data":[{"id":"s1"}]}`)}}}
}

func (r *Rig) Record(
	op string,
) error {
	r.Mu.Lock()
	defer r.Mu.Unlock()
	r.Journal = append(r.Journal, op)
	return r.FailOn[op]
}

func (r *Rig) Ops() []string {
	r.Mu.Lock()
	defer r.Mu.Unlock()
	return slices.Clone(r.Journal)
}

func (r *Rig) Resolve(
	_ engine.APIVersion,
	action string,
	args map[string]any,
) (
	binding.Request,
	error,
) {
	r.Mu.Lock()
	r.Args[action] = args
	r.Mu.Unlock()
	return binding.Request{Method: "POST", Path: "/" + action}, r.Record("resolve:" + action)
}

func (r *Rig) Do(
	_ context.Context,
	request binding.Request,
) (
	client.Response,
	error,
) {
	r.Mu.Lock()
	r.Requests = append(r.Requests, request)
	body := r.Body
	queued := len(r.Sequence) > 0
	if queued {
		body, r.Sequence = r.Sequence[0], r.Sequence[1:]
	}
	reply, scripted := r.Replies[request.Path]
	r.Mu.Unlock()
	if scripted && !queued {
		return reply, r.Record("do:" + request.Path)
	}
	return client.Response{Status: r.Status, Body: []byte(body)}, r.Record("do:" + request.Path)
}

func (r *Rig) ReadUntil(
	_ context.Context,
	event string,
	_ time.Time,
) (
	frame client.Frame,
	err error,
) {
	r.Mu.Lock()
	frame = client.Frame{Event: event}
	if queued := r.Frames[event]; len(queued) > 0 {
		frame.Raw = []byte(queued[0])
		r.Frames[event] = queued[1:]
	}
	r.Mu.Unlock()
	return frame, r.Record("read:" + event)
}

func (r *Rig) Read(
	_ context.Context,
	_ time.Time,
) (
	frame client.Frame,
	err error,
) {
	r.Mu.Lock()
	drained := len(r.Feed) == 0
	if !drained {
		frame, r.Feed = r.Feed[0], r.Feed[1:]
	}
	r.Mu.Unlock()
	err = r.Record("read:any")
	if drained {
		return client.Frame{}, errors.Join(client.ErrEventNotSeen, err)
	}
	return frame, err
}

func (r *Rig) Subscribe(
	scope string,
) error {
	return r.Record("subscribe:" + scope)
}

func (r *Rig) Reopen(
	context.Context,
) error {
	return r.Record("reopen")
}

func (r *Rig) Run(
	_ context.Context,
	stdin string,
	args ...string,
) (
	client.CLIResult,
	error,
) {
	r.Mu.Lock()
	r.Stdin = stdin
	r.Mu.Unlock()
	return r.Result, r.Record("cli:" + strings.Join(args, " "))
}

func (r *Rig) Inject(
	_ context.Context,
	fault condition.Fault,
) error {
	return r.Record("inject:" + fault.Kind + ":" + fault.On)
}

func (r *Rig) WaitHealthy(
	context.Context,
) error {
	return r.Record("healthy")
}

func (r *Rig) Key(
	_ context.Context,
	chord string,
) error {
	return r.Record("key:" + chord)
}

func (r *Rig) Click(
	_ context.Context,
	target string,
	button string,
	count int,
) error {
	return r.Record("click:" + target + ":" + button + ":" + strconv.Itoa(count))
}

func (r *Rig) Drag(
	_ context.Context,
	from string,
	to string,
) error {
	return r.Record("drag:" + from + ":" + to)
}

func (r *Rig) SetText(
	_ context.Context,
	text string,
) error {
	return r.Record("clipboard-text:" + text)
}

func (r *Rig) SetImage(
	_ context.Context,
	path string,
) error {
	return r.Record("clipboard-image:" + path)
}

func (r *Rig) Activate(
	_ context.Context,
	path []string,
) error {
	return r.Record("menu:" + strings.Join(path, ">"))
}

func (r *Rig) Type(
	_ context.Context,
	text string,
) error {
	return r.Record("type:" + text)
}

func (r *Rig) Query(
	_ context.Context,
	label string,
) (
	string,
	error,
) {
	return r.PaneText, r.Record("query:" + label)
}

func (r *Rig) Snapshot(
	context.Context,
) (
	elements []observe.Element,
	err error,
) {
	err = r.Record("snapshot")
	r.Mu.Lock()
	defer r.Mu.Unlock()
	if r.Late > 0 {
		r.Late--
		return nil, err
	}
	if r.Restarted && r.Relaunched != nil {
		return r.Relaunched, err
	}
	return r.Elements, err
}

func (r *Rig) Eval(
	_ context.Context,
	label string,
	script string,
) (
	string,
	error,
) {
	return r.PaneValue, r.Record("eval:" + label + ":" + script)
}

func (r *Rig) Advance(
	_ context.Context,
	by time.Duration,
) error {
	return r.Record("advance:" + by.String())
}

func (r *Rig) Settled(
	context.Context,
) error {
	return r.Record("settled")
}

func (r *Rig) Restart(
	context.Context,
) error {
	r.Mu.Lock()
	r.Restarted = true
	r.Mu.Unlock()
	return r.Record("restart")
}

func (r *Rig) Disable(
	_ context.Context,
	extension string,
) error {
	return r.Record("disable:" + extension)
}

func (r *Rig) Enable(
	_ context.Context,
	extension string,
) error {
	return r.Record("enable:" + extension)
}

func (r *Rig) Approve(
	_ context.Context,
	extension string,
) error {
	return r.Record("approve:" + extension)
}

func (r *Rig) Crash(
	_ context.Context,
	extension string,
) error {
	return r.Record("crash:" + extension)
}

func (r *Rig) Uninstall(
	_ context.Context,
	extension string,
) error {
	return r.Record("uninstall:" + extension)
}

func (r *Rig) Install(
	_ context.Context,
	extension string,
) error {
	return r.Record("install:" + extension)
}

func (r *Rig) Close(
	context.Context,
) error {
	return r.Record("close")
}

func (r *Rig) Open(
	context.Context,
	verdict.Job,
) (
	stage.Session,
	error,
) {
	if err := r.Record("open"); err != nil {
		return stage.Session{}, err
	}
	shell := desk.Shell{Keys: r, Clicks: r, Drags: r, Menus: r, Paste: r, Panes: r, Clock: r, Restarter: r, Snapshots: r, Supervision: r}
	if r.Shellless {
		shell = desk.Shell{}
	}
	var engineClock observe.Clock
	if !r.Engineless {
		engineClock = r
	}
	return stage.Session{
		Engine:   engineClock,
		Version:  engine.V1,
		Root:     r.Root,
		Resolver: r,
		Scope:    ledger.NewScope(r.Testdata),
		Hosts:    r.Hosts,
		Link:     r,
		Device:   r.Device,
		Streams:  r,
		Commands: r,
		Faults:   r,
		Health:   r,
		Shell:    shell,
		Extensions: operator.Extensions{
			Toggler:     r,
			Crasher:     r,
			Reinstaller: r,
			Approver:    r,
		},
		Keep:  func() error { return r.Record("keep") },
		Close: r.Close,
	}, nil
}

func JobOf(
	name condition.Variant,
	when []script.Step,
	then []script.Check,
	given ...arrange.Fixture,
) verdict.Job {
	return verdict.Job{
		Case:     verdict.Case{ID: "UF-THR-03", Surface: kind.SurfaceShell, Variant: name},
		Scenario: scenario.Scenario{ID: "UF-THR-03", Given: given, When: when, Then: then},
	}
}

func Post(
	action string,
) script.Step {
	return script.Step{Post: &invoke.Call{Action: action}}
}
