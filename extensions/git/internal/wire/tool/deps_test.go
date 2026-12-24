package tool_test

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/review/placement"

	port "github.com/char2cs/crowbar/extensions/git/internal/review/port"
	record "github.com/char2cs/crowbar/extensions/git/internal/review/record"
	render "github.com/char2cs/crowbar/extensions/git/internal/review/render"
	invoke "github.com/char2cs/crowbar/extensions/git/internal/tool/invoke"

	"github.com/char2cs/crowbar/extensions/git/internal/diff/scan"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/summary"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	spec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	"github.com/char2cs/crowbar/extensions/git/internal/review"
	"github.com/char2cs/crowbar/extensions/git/internal/tool"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/tool"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/call"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/clock"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/storage"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/turn"
)

const (
	worktreeOwner = "repo:/work/app/wt:/work/wt/feat"
	baseCommit    = "abc123"
)

type storeView struct {
	storage *storage.Storage
}

func (s storeView) Get(key string) (
	entry record.Entry,
	found bool,
	err error,
) {
	stored, found, err := s.storage.Get(key)
	return record.Entry{Value: stored.Value, Revision: stored.Revision}, found, err
}

func (s storeView) List(prefix string) (
	keys []string,
	err error,
) {
	return s.storage.List(prefix)
}

func (s storeView) Set(
	key string,
	value []byte,
	ifRevision uint64,
) error {
	_, err := s.storage.Set(key, value, &ifRevision)
	return err
}

func (s storeView) Delete(
	key string,
	ifRevision uint64,
) error {
	return s.storage.Delete(key, &ifRevision)
}

type waitView struct {
	calls *call.Fake
}

func (w waitView) List(topic string) []string {
	return w.calls.List(topic)
}

func (w waitView) Complete(
	waitID string,
	value render.ToolResult,
) error {
	return w.calls.Complete(waitID, turn.ToolResult{Text: value.Text})
}

func (w waitView) Pending(
	timeoutMS uint64,
	onTimeout answer.ToolResult,
	topic string,
) (
	waitID string,
	err error,
) {
	return w.calls.Pending(timeoutMS, turn.ToolResult{Text: onTimeout.Text}, topic), nil
}

type noAvatars struct{}

func (noAvatars) DataURL(string) (
	dataURL string,
	err error,
) {
	return "", errors.New("no avatars")
}

type sequentialMinter struct {
	issued int
}

func (m *sequentialMinter) Mint() string {
	m.issued++
	return fmt.Sprintf("id-%d", m.issued)
}

type scriptedDiff struct {
	files   []summary.Summary
	outline []scan.FileOutline
	err     error
	dirs    []string
	refs    []string
}

func (d *scriptedDiff) Files(
	dir string,
	ref string,
) (
	files []summary.Summary,
	err error,
) {
	d.dirs, d.refs = append(d.dirs, dir), append(d.refs, ref)
	return d.files, d.err
}

func (d *scriptedDiff) Outline(
	dir string,
	ref string,
) (
	files []scan.FileOutline,
	err error,
) {
	d.dirs, d.refs = append(d.dirs, dir), append(d.refs, ref)
	return d.outline, d.err
}

type fixedRefs struct {
	err   error
	calls []invocation.Call
}

func (f *fixedRefs) Base(invoked invocation.Call) (
	ref string,
	err error,
) {
	f.calls = append(f.calls, invoked)
	return baseCommit, f.err
}

type noFolders struct{}

func (noFolders) List(string) (
	folders []spec.Folder,
	err error,
) {
	return nil, nil
}

type namedBranch struct{}

func (namedBranch) BranchOut(
	_ invocation.Call,
	args string,
) (
	outcome answer.ToolOutcome,
	err error,
) {
	return answer.ToolOutcome{Result: answer.ToolResult{Text: "out:" + args}}, nil
}

func (namedBranch) SetBranchName(
	_ invocation.Call,
	args string,
) (
	outcome answer.ToolOutcome,
	err error,
) {
	return answer.ToolOutcome{Result: answer.ToolResult{Text: "name:" + args}}, nil
}

type rig struct {
	host   *fake.Host
	diff   *scriptedDiff
	refs   *fixedRefs
	router guest.Router
}

func newRig(t *testing.T) (built *rig) {
	t.Helper()
	host := fake.NewHost(t.TempDir())
	waits := waitView{calls: host.Calls}
	service := review.New(port.Deps{
		Reader:  storeView{storage: host.Storage},
		Writer:  storeView{storage: host.Storage},
		Events:  host.Events,
		Calls:   waits,
		Avatars: noAvatars{},
		Clock:   clock.New(time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)),
		Minter:  &sequentialMinter{},
		Files:   fake.NoSides{},
	})
	built = &rig{host: host, diff: &scriptedDiff{}, refs: &fixedRefs{}}
	deps := wire.NewDeps(wire.Ports{
		Reviews:  placement.NewListing(service, fake.NoSides{}),
		Comments: service,
		Diff:     built.diff,
		Refs:     built.refs,
		Pending:  waits,
		Branch:   namedBranch{},
		Folders:  noFolders{},
	})
	built.router = guest.NewRouter(guest.Routes{Tools: tool.New(deps).Tools()})
	return built
}

func agentCall() invocation.Call {
	return invocation.Call{
		FolderKey:   "folder",
		OwnedFolder: worktreeOwner,
		ThreadID:    "chat-1",
		Origin:      invocation.Origin{Kind: invocation.OriginAgent, Name: "claude"},
	}
}

func (r *rig) call(
	t *testing.T,
	name string,
	args string,
) answer.ToolOutcome {
	t.Helper()
	outcome, err := r.router.Tool(name, agentCall(), args)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return outcome
}

func (r *rig) withChangedFile() {
	r.diff.files = []summary.Summary{{Path: "a.go", Status: "M", Additions: 4, Deletions: 1}}
	r.diff.outline = []scan.FileOutline{{Path: "a.go", Hunks: []scan.HunkShape{{NewStart: 1, NewLines: 5}}}}
}

type flowStep struct {
	name string
	tool string
	args string
	want string
}

func (step flowStep) run(r *rig) func(t *testing.T) {
	return func(t *testing.T) {
		if got := r.call(t, step.tool, step.args).Result.Text; got != step.want {
			t.Fatalf("got %q, want %q", got, step.want)
		}
	}
}

func TestToolsReproduceTheReviewFlowOverTheHost(t *testing.T) {
	r := newRig(t)
	r.withChangedFile()
	steps := []flowStep{
		{"branch out", invoke.NameBranchOut, `{"name":"x"}`, `out:{"name":"x"}`},
		{"rename", invoke.NameSetBranch, `{"name":"y"}`, `name:{"name":"y"}`},
		{"no threads", invoke.NameList, `{}`, "No review threads."},
		{
			"post", invoke.NamePost, `{"filePath":"a.go","startLine":2,"endLine":3,"side":"right","body":"nit"}`,
			"Posted review comment id-1 on a.go:2-3 (right side).",
		},
		{"reply", invoke.NameReply, `{"threadId":"id-1","body":"again"}`, "Replied to review thread id-1."},
		{"resolve", invoke.NameResolve, `{"threadId":"id-1"}`, "Resolved review thread id-1."},
		{"all resolved", invoke.NameList, `{}`, "No review threads."},
	}
	for _, step := range steps {
		t.Run(step.name, step.run(r))
	}
}

func TestListShowsAgentPostsWithTheirAuthor(t *testing.T) {
	r := newRig(t)
	r.withChangedFile()
	r.call(t, invoke.NamePost, `{"filePath":"a.go","startLine":2,"endLine":3,"side":"right","body":"nit"}`)
	got := r.call(t, invoke.NameList, `{}`).Result.Text
	for _, want := range []string{"id-1", "a.go:2-3", "right", "unresolved", "claude"} {
		if !strings.Contains(got, want) {
			t.Fatalf("list %q lacks %q", got, want)
		}
	}
}

func TestScopeReadsTheDiffOfTheWorktree(t *testing.T) {
	r := newRig(t)
	r.withChangedFile()
	got := r.call(t, invoke.NameScope, `{}`).Result.Text
	if !strings.Contains(got, baseCommit) || !strings.Contains(got, "a.go") {
		t.Fatalf("scope = %q", got)
	}
	if !slices.Equal(r.diff.dirs, []string{"/work/wt/feat", "/work/wt/feat"}) {
		t.Fatalf("dirs = %v", r.diff.dirs)
	}
}

func TestWaitOpensAPendingWaitUnderTheOwner(t *testing.T) {
	r := newRig(t)
	outcome := r.call(t, invoke.NameWaitComments, `{}`)
	open := r.host.Calls.List(worktreeOwner)
	if !slices.Equal(open, []string{outcome.WaitID}) {
		t.Fatalf("wait id %q, open waits %v", outcome.WaitID, open)
	}
}
