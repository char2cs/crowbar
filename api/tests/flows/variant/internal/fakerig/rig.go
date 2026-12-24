package fakerig

import (
	"context"
	"net/http"

	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/variant/desk"
	"github.com/char2cs/crowbar/api/tests/flows/variant/endpoint"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/driver"
	"github.com/char2cs/crowbar/api/tests/flows/variant/ledger"
	"github.com/char2cs/crowbar/api/tests/flows/variant/observe"
	"github.com/char2cs/crowbar/api/tests/flows/variant/operator"
	"github.com/char2cs/crowbar/api/tests/flows/variant/stage"
	"github.com/char2cs/crowbar/api/tests/flows/variant/verdict"
)

type Rig struct {
	driver.Log
	driver.Endpoint
	driver.Controls
	driver.Admin
	Shellless  bool
	Engineless bool
	Root       string
	Testdata   string
	Hosts      map[string]endpoint.Host
	Device     endpoint.Link
	freed      func()
}

func New() (
	r *Rig,
) {
	r = &Rig{}
	r.Log = driver.Log{FailOn: map[string]error{}}
	r.Endpoint = driver.Endpoint{
		Log:     &r.Log,
		Status:  http.StatusOK,
		Body:    `{"data":{}}`,
		Args:    map[string]map[string]any{},
		Replies: map[string]client.Response{"/space.list": {Status: http.StatusOK, Body: []byte(`{"data":[{"id":"s1"}]}`)}},
	}
	r.Controls = driver.Controls{Log: &r.Log}
	r.Admin = driver.Admin{Log: &r.Log}
	return r
}

func (r *Rig) Inject(
	_ context.Context,
	fault condition.Fault,
) error {
	return r.Record("inject:" + fault.Kind + ":" + fault.On)
}

func (r *Rig) Fill() error {
	healthy := r.Status
	r.Status = http.StatusInsufficientStorage
	r.freed = func() { r.Status = healthy }
	return r.Record("fill")
}

func (r *Rig) Free() error {
	if r.freed != nil {
		r.freed()
	}
	return r.Record("free")
}

func (r *Rig) WaitHealthy(
	context.Context,
) error {
	return r.Record("healthy")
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
		Version:  daemon.V1,
		Root:     r.Root,
		Resolver: r,
		Scope:    ledger.NewScope(r.Testdata),
		Hosts:    r.Hosts,
		Link:     r,
		Device:   r.Device,
		Streams:  r,
		Commands: r,
		Faults:   r,
		Disk:     r,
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
