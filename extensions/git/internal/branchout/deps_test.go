package branchout_test

import (
	"strings"

	branchoutnotice "github.com/char2cs/crowbar/extensions/git/internal/branchout/notice"
	branchop "github.com/char2cs/crowbar/extensions/git/internal/branchout/operation"
	branchoutowner "github.com/char2cs/crowbar/extensions/git/internal/branchout/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/record"
	branchoutthread "github.com/char2cs/crowbar/extensions/git/internal/branchout/thread"
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	folderowner "github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	folderrecord "github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	hostfolder "github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	hostfolderspec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/decoration"
	fakefolder "github.com/char2cs/crowbar/extensions/git/tests/fake/folder"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/operation"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/process"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/view"

	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree/port"
)

type execGit struct {
	exec    *process.Exec
	failure error
	before  func(args []string)
}

func (g *execGit) Run(
	dir string,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	if g.failure != nil {
		return cli.Result{}, g.failure
	}
	if g.before != nil {
		g.before(args)
	}
	child, err := g.exec.Run(process.Command{Template: gitTemplate, Args: args, Cwd: dir})
	if err != nil {
		return cli.Result{}, err
	}
	stdout, stderr := child.Output()
	exit, err := child.Wait()
	return cli.Result{Stdout: string(stdout), Stderr: string(stderr), ExitCode: int(exit)}, err
}

type gitWorktrees struct {
	git     *execGit
	failure error
	removed []string
}

func (w *gitWorktrees) AddBranch(
	repo string,
	path string,
	branch string,
	start string,
) (
	sha string,
	err error,
) {
	if w.failure != nil {
		return "", w.failure
	}
	added, err := w.real().AddBranch(repo, path, branch, start)
	return added.StartSha, err
}

func (w *gitWorktrees) CaseTwin(
	repo string,
	branch string,
) (
	twin string,
	err error,
) {
	return w.real().CaseTwin(repo, branch)
}

func (w *gitWorktrees) real() *worktree.Service {
	return worktree.New(runner{git: w.git}, &recorder{}, func() []string { return nil }, fake.OwnedWorktrees(), fake.DiskPaths{})
}

type runner struct {
	git *execGit
}

func (r runner) Run(req port.Request) (
	result port.Result,
	err error,
) {
	ran, err := r.git.Run(req.Cwd, req.Args...)
	return port.Result{Stdout: ran.Stdout, Stderr: ran.Stderr, ExitCode: ran.ExitCode}, err
}

func (w *gitWorktrees) Remove(
	repo string,
	path string,
) {
	w.removed = append(w.removed, path)
	_ = w.run(repo, "worktree", "remove", "--force", path)
}

func (w *gitWorktrees) run(
	repo string,
	args ...string,
) error {
	result, err := w.git.Run(repo, args...)
	if err != nil {
		return err
	}
	return cli.RequireSuccess(args[0], result)
}

type testKeys struct{}

func (testKeys) Parse(key string) (
	owner branchoutowner.Owner,
	found bool,
) {
	rest, found := strings.CutPrefix(key, repoPrefix)
	if !found {
		return branchoutowner.Owner{}, false
	}
	if root, path, split := strings.Cut(rest, worktreeMark); split {
		return branchoutowner.Owner{Kind: branchoutowner.KindWorktree, Root: root, Path: path}, true
	}
	if root, _, split := strings.Cut(rest, branchMark); split {
		return branchoutowner.Owner{Kind: branchoutowner.KindPlaceholder, Root: root}, true
	}
	return branchoutowner.Owner{Kind: branchoutowner.KindRepo, Root: rest}, true
}

func (k testKeys) Placed(
	key string,
	path *string,
) (
	owner branchoutowner.Owner,
	found bool,
) {
	owner, found = k.Parse(key)
	placed, _ := folderowner.ParsePlaced(key, folderrecord.PathText(path))
	owner.Kind, owner.Path = branchoutowner.Kind(placed.Kind), placed.Path
	return owner, found
}

func (testKeys) Worktree(
	root string,
	path string,
) string {
	return repoPrefix + root + worktreeMark + path
}

type hostThreads struct {
	host    *fake.Host
	pending map[string]string
	failed  map[string]string
}

func (t *hostThreads) Get(id string) (
	thread branchoutthread.Thread,
	err error,
) {
	info, err := t.host.Threads.Get(id)
	if err != nil {
		return branchoutthread.Thread{}, err
	}
	if info.LastTurn != nil {
		thread.LastTurn = info.LastTurn.ID
	}
	thread.PendingMove = t.pending[id]
	thread.MoveFailed = t.failed[id]
	return thread, nil
}

func (t *hostThreads) Move(
	thread string,
	folder string,
	prepare string,
	values string,
) error {
	if err := t.host.Threads.Move(thread, folder, &prepare, &values); err != nil {
		return err
	}
	t.pending[thread] = folder
	return nil
}

type hostNotices struct {
	host *fake.Host
}

func (n hostNotices) Set(
	thread string,
	notice branchoutnotice.Notice,
) error {
	stored := view.Notice{Text: notice.Text, Tone: string(notice.Tone)}
	if notice.Action != "" {
		stored.Action = &notice.Action
	}
	if notice.TurnID != "" {
		stored.TurnID = &notice.TurnID
	}
	for _, param := range notice.Params {
		stored.Params = append(stored.Params, view.Pair{Key: param.Key, Value: param.Value})
	}
	return n.host.Decorations.Set(noticeTarget(thread), noticeSurface, []decoration.Decoration{{Notice: &stored}})
}

func (n hostNotices) Replay(string) error {
	return nil
}

func (n hostNotices) Get(thread string) (
	notice branchoutnotice.Notice,
	found bool,
	err error,
) {
	items := n.host.Decorations.Get(noticeTarget(thread), noticeSurface)
	if len(items) == 0 {
		return branchoutnotice.Notice{}, false, nil
	}
	stored := items[0].Notice
	notice = branchoutnotice.Notice{Text: stored.Text, Tone: branchoutnotice.Tone(stored.Tone)}
	if stored.Action != nil {
		notice.Action = *stored.Action
	}
	if stored.TurnID != nil {
		notice.TurnID = *stored.TurnID
	}
	for _, keyValue := range stored.Params {
		notice.Params = append(notice.Params, branchoutnotice.Param{Key: keyValue.Key, Value: keyValue.Value})
	}
	return notice, true, nil
}

func noticeTarget(thread string) view.Target {
	return view.Target{Kind: view.TargetThread, ID: thread}
}

type hostFolders struct {
	host *fake.Host
}

func (f hostFolders) AllocatePath(
	space string,
	hint string,
) (
	path string,
	err error,
) {
	return f.host.Folders.AllocatePath(space, hint)
}

func (f hostFolders) Upsert(
	space string,
	spec record.Spec,
) error {
	_, err := f.host.Folders.Upsert(toFake(space, spec), nil)
	return err
}

func (f hostFolders) Relabel(
	space string,
	key string,
	label string,
) error {
	_, _, reviser := hostfolder.New(fakefolder.Table(f.host.Folders), unobserved{})
	return reviser.Relabel(space, key, label)
}

type unobserved struct{}

func (unobserved) Written(hostfolderspec.Folder) {}

func (f hostFolders) Remove(
	space string,
	key string,
) error {
	return f.host.Folders.Remove(space, key)
}

func (f hostFolders) List(space string) (
	specs []record.Spec,
	err error,
) {
	listed, err := f.host.Folders.List(space)
	for _, folder := range listed {
		specs = append(specs, fromFake(folder.Spec))
	}
	return specs, err
}

func toFake(
	space string,
	spec record.Spec,
) fakefolder.Spec {
	return fakefolder.Spec{
		SpaceID: space,
		Key:     spec.Key,
		Parent:  spec.Parent,
		Path:    spec.Path,
		Style: fakefolder.Style{
			Icon:      spec.Style.Icon,
			Font:      string(spec.Style.Font),
			Label:     spec.Style.Label,
			Subtext:   spec.Style.Subtext,
			TitleFrom: string(spec.Style.TitleFrom),
			View:      spec.Style.View,
		},
		State:     fakefolder.State{Phase: string(spec.State.Phase), Detail: spec.State.Detail},
		ForThread: spec.ForThread,
	}
}

func fromFake(spec fakefolder.Spec) record.Spec {
	return record.Spec{
		Key:    spec.Key,
		Parent: spec.Parent,
		Path:   spec.Path,
		Style: record.Style{
			Icon:      spec.Style.Icon,
			Font:      record.Font(spec.Style.Font),
			Label:     spec.Style.Label,
			Subtext:   spec.Style.Subtext,
			TitleFrom: record.TitleFrom(spec.Style.TitleFrom),
			View:      spec.Style.View,
		},
		State:     record.State{Phase: record.Phase(spec.State.Phase), Detail: spec.State.Detail},
		ForThread: spec.ForThread,
	}
}

type hostOperation struct {
	operation *operation.Operation
}

func (o hostOperation) Succeed() error {
	return o.operation.Finish(operation.Outcome{Succeeded: true})
}

func (o hostOperation) Fail(reason string) error {
	return o.operation.Finish(operation.Outcome{Text: reason})
}

type hostOperations struct {
	host *fake.Host
}

func (o hostOperations) Start(
	kind string,
	label string,
	folder *string,
	thread *string,
) (
	running branchop.Operation,
	err error,
) {
	started, err := o.host.Operations.Start(kind, label, folder, thread)
	if err != nil {
		return nil, err
	}
	return hostOperation{operation: started}, nil
}

type sequenceNames struct {
	queue []string
}

func (n *sequenceNames) Short() string {
	next := n.queue[0]
	n.queue = n.queue[1:]
	return next
}

type lockSet struct {
	locked map[string]bool
}

func (l lockSet) Locked(owner string) (
	locked bool,
	err error,
) {
	return l.locked[owner], nil
}

type recordingChips struct {
	refreshed []string
}

func (c *recordingChips) Refresh(
	_ string,
	folder string,
) error {
	c.refreshed = append(c.refreshed, folder)
	return nil
}

type recorder struct {
	messages []string
}

func (r *recorder) Warn(message string) {
	r.messages = append(r.messages, message)
}

type fixedOrigins struct {
	parent  string
	start   string
	failure error
}

func (o *fixedOrigins) Parent(
	_ string,
	_ string,
) (
	key string,
	err error,
) {
	return o.parent, o.failure
}

func (o *fixedOrigins) Start(string) string {
	return o.start
}

type countedChanges struct {
	files   map[string]int
	failure error
}

func (c *countedChanges) Count(dir string) (
	files int,
	err error,
) {
	return c.files[dir], c.failure
}
