package invoke_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/tool"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/filescope"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/invoke"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/port"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/thread"
)

func TestDecodeArguments(t *testing.T) {
	tests := []struct {
		name string
		tool string
		args string
		want string
	}{
		{"blank is empty object", invoke.NameList, "", "No review threads."},
		{"whitespace is empty object", invoke.NameList, "  \n", "No review threads."},
		{"unknown fields are ignored", invoke.NameResolve, `{"threadId":"t1","idempotencyKey":"k"}`, "Resolved review thread t1."},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			equal(t, tc.want, newRig().text(t, tc.tool, tc.args))
		})
	}
}

func TestDecodeRejectsMalformedArguments(t *testing.T) {
	for _, name := range []string{
		invoke.NameList, invoke.NameScope, invoke.NamePost, invoke.NameReply, invoke.NameResolve, invoke.NameWaitComments,
	} {
		t.Run(name, func(t *testing.T) {
			failure := newRig().failure(t, name, `{"threadId":`)
			equal(t, guest.KindInvalid, failure.Kind)
			contains(t, failure.Message, "agenttools: arguments are not valid for this tool: ")
		})
	}
}

func equal(
	t *testing.T,
	want any,
	got any,
) {
	t.Helper()
	if !reflect.DeepEqual(want, got) {
		t.Fatalf("want %#v, got %#v", want, got)
	}
}

func newRig() (built *rig) {
	built = &rig{
		threads: &fakeThreads{},
		scopes:  &fakeScopes{},
		pending: &fakePending{id: "git/w-1"},
	}
	service := tool.New(port.Deps{
		BranchOut: fakeBranch{},
		Rename:    fakeBranch{},
		Reader:    built.threads,
		Writer:    built.threads,
		Scopes:    built.scopes,
		Pending:   built.pending,
	})
	built.router = guest.NewRouter(guest.Routes{Tools: service.Tools()})
	return built
}

func contains(
	t *testing.T,
	got string,
	want string,
) {
	t.Helper()
	if !strings.Contains(got, want) {
		t.Fatalf("want %q inside %q", want, got)
	}
}

type rig struct {
	threads *fakeThreads
	scopes  *fakeScopes
	pending *fakePending
	router  *guest.Router
}

func (r *rig) call(
	name string,
	args string,
) (
	outcome guest.ToolOutcome,
	err error,
) {
	return r.router.Tool(name, worktreeCall(), args)
}

func (r *rig) text(
	t *testing.T,
	name string,
	args string,
) string {
	t.Helper()
	outcome, err := r.call(name, args)
	if err != nil {
		t.Fatalf("%s: unexpected error: %v", name, err)
	}
	if outcome.WaitID != "" {
		t.Fatalf("%s: unexpected wait id %q", name, outcome.WaitID)
	}
	return outcome.Result.Text
}

func (r *rig) failure(
	t *testing.T,
	name string,
	args string,
) guest.Error {
	t.Helper()
	_, err := r.call(name, args)
	if err == nil {
		t.Fatalf("%s: expected an error", name)
	}
	return guest.AsError(err)
}

type fakeThreads struct {
	threads   []thread.Thread
	listErr   error
	owner     string
	posted    []thread.Posting
	replied   []thread.Comment
	repliedTo []string
	resolved  []string
	stored    thread.Thread
	writeErr  error
}

func (f *fakeThreads) List(owner string) (
	threads []thread.Thread,
	err error,
) {
	f.owner = owner
	return f.threads, f.listErr
}

func (f *fakeThreads) Post(
	owner string,
	in thread.Posting,
) (
	thread thread.Thread,
	err error,
) {
	f.owner = owner
	f.posted = append(f.posted, in)
	return f.stored, f.writeErr
}

func (f *fakeThreads) Reply(
	owner string,
	id string,
	in thread.Comment,
) error {
	f.owner = owner
	f.repliedTo = append(f.repliedTo, id)
	f.replied = append(f.replied, in)
	return f.writeErr
}

func (f *fakeThreads) Resolve(
	owner string,
	id string,
) error {
	f.owner = owner
	f.resolved = append(f.resolved, id)
	return f.writeErr
}

type fakeScopes struct {
	scope filescope.Scope
	err   error
	owner string
}

func (f *fakeScopes) Scope(owner string) (
	scope filescope.Scope,
	err error,
) {
	f.owner = owner
	return f.scope, f.err
}

type fakePending struct {
	calls []pendingCall
	id    string
	err   error
}

func (f *fakePending) Pending(
	timeoutMS uint64,
	onTimeout guest.ToolResult,
	topic string,
) (
	waitID string,
	err error,
) {
	f.calls = append(f.calls, pendingCall{timeoutMS: timeoutMS, onTimeout: onTimeout, topic: topic})
	return f.id, f.err
}

type fakeBranch struct{}

func (fakeBranch) BranchOut(
	_ guest.Call,
	args string,
) (
	outcome guest.ToolOutcome,
	err error,
) {
	return guest.ToolOutcome{Result: guest.ToolResult{Text: "out:" + args}}, nil
}

func (fakeBranch) SetBranchName(
	_ guest.Call,
	args string,
) (
	outcome guest.ToolOutcome,
	err error,
) {
	return guest.ToolOutcome{Result: guest.ToolResult{Text: "name:" + args}}, nil
}

func worktreeCall() guest.Call {
	return guest.Call{
		FolderKey:   "folder",
		OwnedFolder: "worktree",
		ThreadID:    "chat-1",
		Origin:      guest.Origin{Kind: guest.OriginAgent, Name: "claude"},
	}
}

type pendingCall struct {
	timeoutMS uint64
	onTimeout guest.ToolResult
	topic     string
}
