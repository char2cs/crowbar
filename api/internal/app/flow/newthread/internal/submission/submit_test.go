package submission_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/input"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/request"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/retrieval"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/submission"
	domainsubmit "github.com/char2cs/crowbar/api/internal/domain/extension/submit"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/fact"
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
	calls      []domainsubmit.Call
	places     []input.Placement
	pulls      []input.Retrieval
	stored     []fact.Intent
	items      []domainoperation.Item
	failed     []string
	failing    map[extension.ID]error
	placeErr   error
	pullErr    error
	storeErr   error
	failErr    error
	returned   string
	pulledWith map[extension.ID]request.Footer
}

func (r *submitRig) Submit(
	_ context.Context,
	sent domainsubmit.Call,
) (
	domainsubmit.Result,
	error,
) {
	r.log = append(r.log, "submit:"+sent.Ext.String())
	r.calls = append(r.calls, sent)
	if err := r.failing[sent.Ext]; err != nil {
		return domainsubmit.Result{}, err
	}
	return domainsubmit.Result{Folder: r.returned}, nil
}

func (r *submitRig) Entry(
	_ context.Context,
	in input.Retrieval,
) (
	request.Footer,
	error,
) {
	r.log = append(r.log, "pull:"+in.Ext.String())
	r.pulls = append(r.pulls, in)
	return r.pulledWith[in.Ext], r.pullErr
}

func (r *submitRig) Resolve(
	_ context.Context,
	in input.Placement,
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
	footer     []request.Footer
	configure  func(*submitRig)
	wantLog    []string
	wantFolder string
	wantFailed bool
	wantErr    error
}

const ownerKey = "repo-key"

func TestSubmitRun(t *testing.T) {
	t.Parallel()

	owned := request.Footer{Ext: gitExt, Submit: submitID, Values: json.RawMessage(`{"where":"new"}`)}
	other := request.Footer{Ext: otherExt, Submit: otherSubmit, Values: json.RawMessage(`{"fix":"yes"}`)}
	tests := []submitCase{
		{
			name:       "the owner submits first and then each other contributor",
			owner:      gitExt,
			footer:     []request.Footer{other, owned},
			wantLog:    []string{"submit:git", "progress:git/git.new-thread", "place:git", "submit:lint", "progress:lint/lint.new-thread"},
			wantFolder: placedID,
		},
		{
			name:       "no owner footer runs the contributors only and keeps the thread where it is",
			footer:     []request.Footer{other},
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
			footer:     []request.Footer{owned},
			configure:  func(r *submitRig) { r.pulledWith[otherExt] = other },
			wantLog:    []string{"submit:git", "progress:git/git.new-thread", "place:git", "pull:lint", "store", "submit:lint", "progress:lint/lint.new-thread"},
			wantFolder: placedID,
		},
		{
			name:       "a declared contributor with no footer to offer is passed over",
			owner:      gitExt,
			declared:   []extension.ID{gitExt, otherExt},
			footer:     []request.Footer{owned},
			configure:  func(r *submitRig) { r.pullErr = retrieval.ErrNoFooter },
			wantLog:    []string{"submit:git", "progress:git/git.new-thread", "place:git", "pull:lint"},
			wantFolder: placedID,
		},
		{
			name:       "an owner with no footer fails the thread",
			owner:      gitExt,
			configure:  func(r *submitRig) { r.pullErr = retrieval.ErrNoFooter },
			wantLog:    []string{"pull:git", "fail"},
			wantFailed: true,
			wantErr:    retrieval.ErrNoFooter,
		},
		{
			name:       "a contributor's returned folder never places the thread",
			owner:      gitExt,
			footer:     []request.Footer{owned, other},
			configure:  func(r *submitRig) { r.returned = "ignored" },
			wantLog:    []string{"submit:git", "progress:git/git.new-thread", "place:git", "submit:lint", "progress:lint/lint.new-thread"},
			wantFolder: placedID,
		},
		{
			name:       "an owner that fails stops everything and fails the thread",
			owner:      gitExt,
			footer:     []request.Footer{owned, other},
			configure:  func(r *submitRig) { r.failing[gitExt] = errStore },
			wantLog:    []string{"submit:git", "fail"},
			wantFailed: true,
			wantErr:    errStore,
		},
		{
			name:       "a contributor that fails fails the thread after the owner's success",
			owner:      gitExt,
			footer:     []request.Footer{owned, other},
			configure:  func(r *submitRig) { r.failing[otherExt] = errStore },
			wantLog:    []string{"submit:git", "progress:git/git.new-thread", "place:git", "submit:lint", "fail"},
			wantFailed: true,
			wantErr:    errStore,
		},
		{
			name:       "an owner that placed nothing fails the thread",
			owner:      gitExt,
			footer:     []request.Footer{owned},
			configure:  func(r *submitRig) { r.placeErr = request.ErrNotPlaced },
			wantLog:    []string{"submit:git", "progress:git/git.new-thread", "place:git", "fail"},
			wantFailed: true,
			wantErr:    request.ErrNotPlaced,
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
			footer:     []request.Footer{owned},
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

	rig := &submitRig{failing: map[extension.ID]error{}, pulledWith: map[extension.ID]request.Footer{}}
	if c.configure != nil {
		c.configure(rig)
	}
	submit := submission.New(rig, rig, rig, rig, rig, rig)
	req := createRequest(func(r *request.Request) { r.Footer = c.footer })

	got, err := submit.Run(context.Background(), input.Submission{Request: req, Owner: c.owner, OwnerKey: ownerKey, Declared: c.declared, Attempt: 1})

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
	for _, sent := range rig.calls {
		assert.Equal(t, idempotency.AttemptKey(threadID, 1), sent.Key)
		assert.Equal(t, domainthread.ID(threadID), sent.Thread)
		assert.Equal(t, userDir, sent.Folder)
		assert.Equal(t, c.wantKeyOf(sent.Ext), sent.OwnerKey)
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

const (
	threadID = "0b0c4f4e-5d1c-4a52-9a52-111111111111"
	spaceID  = "space-1"
	userDir  = "notes"
	gitExt   = extension.ID("git")
	submitID = "git.new-thread"
)

var errStore = errors.New("store failed")

func createRequest(
	mutate func(*request.Request),
) (
	req request.Request,
) {
	req = request.Request{ID: threadID, Space: spaceID, Folder: userDir, Prompt: "hello", Surface: agent.SurfaceChat}
	if mutate != nil {
		mutate(&req)
	}
	return req
}
