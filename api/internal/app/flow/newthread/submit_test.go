package newthread_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/fact"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

const (
	otherExt    = extension.ID("lint")
	otherSubmit = "lint.new-thread"
	placedID    = "wt-placed"
)

type submitRig struct {
	log        []string
	calls      []newthread.SubmitCall
	places     []newthread.PlaceInput
	pulls      []newthread.PullInput
	stored     []fact.Intent
	items      []domainoperation.Item
	failed     []string
	failing    map[extension.ID]error
	placeErr   error
	pullErr    error
	storeErr   error
	failErr    error
	returned   string
	pulledWith map[extension.ID]newthread.CreateFooter
}

func (r *submitRig) Submit(
	_ context.Context,
	call newthread.SubmitCall,
) (
	newthread.SubmitResult,
	error,
) {
	r.log = append(r.log, "submit:"+call.Ext.String())
	r.calls = append(r.calls, call)
	if err := r.failing[call.Ext]; err != nil {
		return newthread.SubmitResult{}, err
	}
	return newthread.SubmitResult{Folder: r.returned}, nil
}

func (r *submitRig) Entry(
	_ context.Context,
	in newthread.PullInput,
) (
	newthread.CreateFooter,
	error,
) {
	r.log = append(r.log, "pull:"+in.Ext.String())
	r.pulls = append(r.pulls, in)
	return r.pulledWith[in.Ext], r.pullErr
}

func (r *submitRig) Resolve(
	_ context.Context,
	in newthread.PlaceInput,
) (
	string,
	error,
) {
	r.log = append(r.log, "place:"+in.Owner.String())
	r.places = append(r.places, in)
	return placedID, r.placeErr
}

func (r *submitRig) Store(
	_ context.Context,
	_ string,
	intent fact.Intent,
) error {
	r.log = append(r.log, "store")
	r.stored = append(r.stored, intent)
	return r.storeErr
}

func (r *submitRig) Progress(
	_ context.Context,
	_ string,
	item domainoperation.Item,
) (
	domainoperation.Operation,
	error,
) {
	r.log = append(r.log, "progress:"+item.ID)
	r.items = append(r.items, item)
	return domainoperation.Operation{}, nil
}

func (r *submitRig) Fail(
	_ context.Context,
	id string,
	reason string,
) (
	agent.Thread,
	error,
) {
	r.log = append(r.log, "fail")
	r.failed = append(r.failed, id+":"+reason)
	return agent.Thread{ID: id}, r.failErr
}

type submitCase struct {
	name       string
	owner      extension.ID
	declared   []extension.ID
	footer     []newthread.CreateFooter
	configure  func(*submitRig)
	wantLog    []string
	wantFolder string
	wantFailed bool
	wantErr    error
}

const ownerKey = "repo-key"

func TestSubmitRun(t *testing.T) {
	t.Parallel()

	owned := newthread.CreateFooter{Ext: gitExt, Submit: submitID, Values: json.RawMessage(`{"where":"new"}`)}
	other := newthread.CreateFooter{Ext: otherExt, Submit: otherSubmit, Values: json.RawMessage(`{"fix":"yes"}`)}
	tests := []submitCase{
		{
			name:       "the owner submits first and then each other contributor",
			owner:      gitExt,
			footer:     []newthread.CreateFooter{other, owned},
			wantLog:    []string{"submit:git", "progress:git/git.new-thread", "place:git", "submit:lint", "progress:lint/lint.new-thread"},
			wantFolder: placedID,
		},
		{
			name:       "no owner footer runs the contributors only and keeps the thread where it is",
			footer:     []newthread.CreateFooter{other},
			wantLog:    []string{"submit:lint", "progress:lint/lint.new-thread"},
			wantFolder: userDir,
		},
		{
			name:       "an owner without an answer is pulled and stored before its submit",
			owner:      gitExt,
			configure:  func(r *submitRig) { r.pulledWith[gitExt] = owned },
			wantLog:    []string{"pull:git", "store", "submit:git", "progress:git/git.new-thread", "place:git"},
			wantFolder: placedID,
		},
		{
			name:       "a declared contributor without an answer is pulled after the owner",
			owner:      gitExt,
			declared:   []extension.ID{gitExt, otherExt},
			footer:     []newthread.CreateFooter{owned},
			configure:  func(r *submitRig) { r.pulledWith[otherExt] = other },
			wantLog:    []string{"submit:git", "progress:git/git.new-thread", "place:git", "pull:lint", "store", "submit:lint", "progress:lint/lint.new-thread"},
			wantFolder: placedID,
		},
		{
			name:       "a contributor's returned folder never places the thread",
			owner:      gitExt,
			footer:     []newthread.CreateFooter{owned, other},
			configure:  func(r *submitRig) { r.returned = "ignored" },
			wantLog:    []string{"submit:git", "progress:git/git.new-thread", "place:git", "submit:lint", "progress:lint/lint.new-thread"},
			wantFolder: placedID,
		},
		{
			name:       "an owner that fails stops everything and fails the thread",
			owner:      gitExt,
			footer:     []newthread.CreateFooter{owned, other},
			configure:  func(r *submitRig) { r.failing[gitExt] = errStore },
			wantLog:    []string{"submit:git", "fail"},
			wantFailed: true,
			wantErr:    errStore,
		},
		{
			name:       "a contributor that fails fails the thread after the owner's success",
			owner:      gitExt,
			footer:     []newthread.CreateFooter{owned, other},
			configure:  func(r *submitRig) { r.failing[otherExt] = errStore },
			wantLog:    []string{"submit:git", "progress:git/git.new-thread", "place:git", "submit:lint", "fail"},
			wantFailed: true,
			wantErr:    errStore,
		},
		{
			name:       "an owner that placed nothing fails the thread",
			owner:      gitExt,
			footer:     []newthread.CreateFooter{owned},
			configure:  func(r *submitRig) { r.placeErr = newthread.ErrNotPlaced },
			wantLog:    []string{"submit:git", "progress:git/git.new-thread", "place:git", "fail"},
			wantFailed: true,
			wantErr:    newthread.ErrNotPlaced,
		},
		{
			name:       "a failed pull fails the thread",
			owner:      gitExt,
			configure:  func(r *submitRig) { r.pullErr = errStore },
			wantLog:    []string{"pull:git", "fail"},
			wantFailed: true,
			wantErr:    errStore,
		},
		{
			name:       "an intent that cannot be stored fails the thread",
			owner:      gitExt,
			configure:  func(r *submitRig) { r.pulledWith[gitExt] = owned; r.storeErr = errStore },
			wantLog:    []string{"pull:git", "store", "fail"},
			wantFailed: true,
			wantErr:    errStore,
		},
		{
			name:       "a thread that cannot be failed reports both errors",
			owner:      gitExt,
			footer:     []newthread.CreateFooter{owned},
			configure:  func(r *submitRig) { r.failing[gitExt] = errStore; r.failErr = errOther },
			wantLog:    []string{"submit:git", "fail"},
			wantFailed: true,
			wantErr:    errOther,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c submitCase) check(t *testing.T) {
	t.Parallel()

	rig := &submitRig{failing: map[extension.ID]error{}, pulledWith: map[extension.ID]newthread.CreateFooter{}}
	if c.configure != nil {
		c.configure(rig)
	}
	submit := newthread.NewSubmit(rig, rig, rig, rig, rig, rig)
	req := request(func(r *newthread.CreateRequest) { r.Footer = c.footer })

	got, err := submit.Run(context.Background(), newthread.SubmitInput{Request: req, Owner: c.owner, OwnerKey: ownerKey, Declared: c.declared, Attempt: 1})

	assert.Equal(t, c.wantLog, rig.log)
	assert.Equal(t, c.wantFailed, len(rig.failed) == 1)
	if c.wantErr != nil {
		require.ErrorIs(t, err, c.wantErr)
		return
	}
	require.NoError(t, err)
	assert.Equal(t, c.wantFolder, got.Folder)
	assert.Len(t, rig.items, len(rig.calls))
	for _, intent := range rig.stored {
		assert.Equal(t, domainoperation.ThreadCreate.String(), intent.Action.ID)
		assert.Equal(t, threadID, intent.Action.Target)
		assert.Contains(t, string(intent.Action.Values), `"footer"`)
	}
	for _, pull := range rig.pulls {
		assert.Equal(t, c.wantKeyOf(pull.Ext), pull.OwnerKey)
	}
	for _, call := range rig.calls {
		assert.Equal(t, idempotency.AttemptKey(threadID, 1), call.Key)
		assert.Equal(t, domainthread.ID(threadID), call.Thread)
		assert.Equal(t, userDir, call.Folder)
		assert.Equal(t, c.wantKeyOf(call.Ext), call.OwnerKey)
	}
}

var errOther = errors.New("fail thread failed")

func (c submitCase) wantKeyOf(
	ext extension.ID,
) string {
	if c.owner != "" && ext == c.owner {
		return ownerKey
	}
	return ""
}
