package anchor_test

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/tool"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/filescope"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/invoke"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/port"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/thread"
)

func postArgsFor(
	path string,
	start int,
	end int,
	side string,
	body string,
) string {
	return fmt.Sprintf(`{"filePath":%q,"startLine":%d,"endLine":%d,"side":%q,"body":%q}`, path, start, end, side, body)
}

func outlineRig(files ...filescope.FileOutline) *rig {
	built := newRig()
	built.scopes.scope.Outline = files
	built.threads.stored = thread.Thread{ID: "t1", FilePath: "a.go", StartLine: 1, EndLine: 1, Side: thread.SideRight}
	return built
}

func TestPostRefusesBadArgumentsBeforeAnyWrite(t *testing.T) {
	tests := []struct {
		name string
		args string
		want string
	}{
		{"bad side", postArgsFor("a.go", 1, 1, "middle", "b"), `agenttools: post_review_comment: side must be "left" or "right", got "middle"`},
		{"zero start", postArgsFor("a.go", 0, 1, "right", "b"), "agenttools: post_review_comment: startLine 0 and endLine 1 are not a line range; lines are 1-based and endLine must not precede startLine"},
		{"inverted range", postArgsFor("a.go", 5, 2, "right", "b"), "agenttools: post_review_comment: startLine 5 and endLine 2 are not a line range; lines are 1-based and endLine must not precede startLine"},
		{"blank body", postArgsFor("a.go", 1, 1, "right", "  "), "agenttools: post_review_comment: body must not be empty"},
		{"oversized body", postArgsFor("a.go", 1, 1, "right", strings.Repeat("é", 4001)), "agenttools: post_review_comment: body is 4001 characters, over the 4000-character limit; shorten it and call again"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			built := outlineRig(filescope.FileOutline{Path: "a.go", Hunks: []filescope.Hunk{{NewStart: 1, NewLines: 9}}})
			failure := built.failure(t, invoke.NamePost, tc.args)
			equal(t, problem.KindInvalid, failure.Kind)
			equal(t, tc.want, failure.Message)
			equal(t, 0, len(built.threads.posted))
		})
	}
}

func TestPostAcceptsAnchorsInsideOneHunk(t *testing.T) {
	file := filescope.FileOutline{
		Path: "new.go", OldPath: "old.go",
		Hunks: []filescope.Hunk{{OldStart: 10, OldLines: 3, NewStart: 20, NewLines: 4}},
	}
	tests := []struct {
		name string
		args string
	}{
		{"whole right hunk", postArgsFor("new.go", 20, 23, "right", "b")},
		{"single right line", postArgsFor("new.go", 21, 21, "right", "b")},
		{"left side", postArgsFor("new.go", 10, 12, "left", "b")},
		{"by old path", postArgsFor("old.go", 20, 20, "right", "b")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			built := outlineRig(file)
			built.text(t, invoke.NamePost, tc.args)
			equal(t, 1, len(built.threads.posted))
		})
	}
}

func TestPostRefusesAnchorsOutsideAHunk(t *testing.T) {
	two := filescope.FileOutline{Path: "a.go", Hunks: []filescope.Hunk{{NewStart: 1, NewLines: 3}, {NewStart: 10, NewLines: 3}}}
	rightOnly := filescope.FileOutline{Path: "a.go", Hunks: []filescope.Hunk{{NewStart: 1, NewLines: 3}}}
	leftOnly := filescope.FileOutline{Path: "a.go", Hunks: []filescope.Hunk{{OldStart: 4, OldLines: 2}}}
	binary := filescope.FileOutline{Path: "a.go"}
	tests := []struct {
		name string
		file filescope.FileOutline
		args string
		want string
	}{
		{
			"spans two hunks", two, postArgsFor("a.go", 2, 11, "right", "b"),
			"agenttools: post_review_comment: lines 2-11 of a.go are not inside a single changed hunk on the right side. " +
				"A comment must sit entirely within ONE changed range — a range that spans two hunks, or that covers the " +
				"unchanged lines between them, is refused. The changed ranges of a.go on the right side are: 1-3, 10-12. " +
				"Re-anchor inside one of them; get_review_scope lists the files this review covers.",
		},
		{
			"one past the end", rightOnly, postArgsFor("a.go", 3, 4, "right", "b"),
			"agenttools: post_review_comment: lines 3-4 of a.go are not inside a single changed hunk on the right side. " +
				"A comment must sit entirely within ONE changed range — a range that spans two hunks, or that covers the " +
				"unchanged lines between them, is refused. The changed ranges of a.go on the right side are: 1-3. " +
				"Re-anchor inside one of them; get_review_scope lists the files this review covers.",
		},
		{
			"side has no changes", leftOnly, postArgsFor("a.go", 1, 1, "right", "b"),
			"agenttools: post_review_comment: lines 1-1 of a.go cannot be anchored on the right side: that side of the file " +
				"has no changed lines at all. It changed only on the left side, where the ranges are: 4-5. " +
				`Re-anchor with side="left".`,
		},
		{
			"binary file", binary, postArgsFor("a.go", 1, 1, "right", "b"),
			"agenttools: post_review_comment: lines 1-1 of a.go cannot be anchored: git reports no line-level changes for " +
				"this file on either side, which is what a binary file looks like. It cannot carry an anchored comment; " +
				"get_review_scope lists the files that can.",
		},
		{
			"file not in review", rightOnly, postArgsFor("zzz.go", 1, 1, "right", "b"),
			"agenttools: zzz.go is not part of this review; call get_review_scope for the changed files",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			built := outlineRig(tc.file)
			failure := built.failure(t, invoke.NamePost, tc.args)
			equal(t, problem.KindInvalid, failure.Kind)
			equal(t, tc.want, failure.Message)
			equal(t, 0, len(built.threads.posted))
		})
	}
}

func TestPostNamesTheRangesNearestTheAnchor(t *testing.T) {
	hunks := make([]filescope.Hunk, 0, 10)
	for index := range 10 {
		hunks = append(hunks, filescope.Hunk{NewStart: 10*index + 1, NewLines: 2})
	}
	tests := []struct {
		name    string
		partial bool
		want    string
	}{
		{"hidden ranges", false, "are: 21-22, 31-32, 41-42, 51-52, 61-62, 71-72, 81-82, 91-92 (2 further changed ranges in this file are not listed). Re-anchor"},
		{"partial outline", true, "(2 further changed ranges in this file are not listed) (this file has more hunks than the review's outline collected, so ranges below the last one listed are unknown). Re-anchor"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			built := outlineRig(filescope.FileOutline{Path: "a.go", Hunks: hunks, IsPartial: tc.partial})
			failure := built.failure(t, invoke.NamePost, postArgsFor("a.go", 80, 81, "right", "b"))
			contains(t, failure.Message, tc.want)
		})
	}
}

func TestPostNearestRangesClampAtTheFront(t *testing.T) {
	hunks := make([]filescope.Hunk, 0, 10)
	for index := range 10 {
		hunks = append(hunks, filescope.Hunk{NewStart: 10*index + 1, NewLines: 2})
	}
	built := outlineRig(filescope.FileOutline{Path: "a.go", Hunks: hunks})
	failure := built.failure(t, invoke.NamePost, postArgsFor("a.go", 5, 6, "right", "b"))
	contains(t, failure.Message, "are: 1-2, 11-12, 21-22, 31-32, 41-42, 51-52, 61-62, 71-72 (2 further")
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
	outcome answer.ToolOutcome,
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
) problem.Error {
	t.Helper()
	_, err := r.call(name, args)
	if err == nil {
		t.Fatalf("%s: expected an error", name)
	}
	return problem.AsError(err)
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
	onTimeout answer.ToolResult,
	topic string,
) (
	waitID string,
	err error,
) {
	f.calls = append(f.calls, pendingCall{timeoutMS: timeoutMS, onTimeout: onTimeout, topic: topic})
	return f.id, f.err
}

func worktreeCall() invocation.Call {
	return invocation.Call{
		FolderKey:   "folder",
		OwnedFolder: "worktree",
		ThreadID:    "chat-1",
		Origin:      invocation.Origin{Kind: invocation.OriginAgent, Name: "claude"},
	}
}

type fakeBranch struct{}

func (fakeBranch) BranchOut(
	_ invocation.Call,
	args string,
) (
	outcome answer.ToolOutcome,
	err error,
) {
	return answer.ToolOutcome{Result: answer.ToolResult{Text: "out:" + args}}, nil
}

func (fakeBranch) SetBranchName(
	_ invocation.Call,
	args string,
) (
	outcome answer.ToolOutcome,
	err error,
) {
	return answer.ToolOutcome{Result: answer.ToolResult{Text: "name:" + args}}, nil
}

type pendingCall struct {
	timeoutMS uint64
	onTimeout answer.ToolResult
	topic     string
}
