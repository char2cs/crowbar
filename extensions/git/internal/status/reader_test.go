package status_test

import (
	"errors"
	"maps"
	"strconv"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/status"
	"github.com/char2cs/crowbar/extensions/git/internal/status/porcelain"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/process"
)

func entryKinds(entries map[string]porcelain.Entry) (kinds map[string]porcelain.Kind) {
	kinds = map[string]porcelain.Kind{}
	for _, entry := range entries {
		kinds[entry.Path] = entry.Kind
	}
	return kinds
}

type realCase struct {
	name  string
	setup func(repo *fake.Repo)
	want  map[string]porcelain.Kind
}

func (tc realCase) run(t *testing.T) {
	repo := fake.NewRepo(t)
	tc.setup(repo)
	snap, entries, err := status.ReadAll(status.New(status.NewExecGit(repo), &status.Notes{}), repo.Dir(), "")
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if got := entryKinds(entries); !maps.Equal(got, tc.want) {
		t.Fatalf("entries = %v, want %v", got, tc.want)
	}
	if snap.Branch != "main" || !snap.HasCommits {
		t.Fatalf("snapshot = %+v", snap)
	}
}

func TestReadRealRepository(t *testing.T) {
	cases := []realCase{
		{
			name: "staged and unstaged modification",
			setup: func(repo *fake.Repo) {
				repo.Write("a.txt", "changed\n")
				repo.Git("add", "a.txt")
				repo.Write("a.txt", "changed again\n")
			},
			want: map[string]porcelain.Kind{"a.txt": porcelain.KindModified},
		},
		{
			name: "rename",
			setup: func(repo *fake.Repo) {
				repo.Git("mv", "a.txt", "renamed file.txt")
			},
			want: map[string]porcelain.Kind{"renamed file.txt": porcelain.KindRenamed},
		},
		{
			name: "added and deleted",
			setup: func(repo *fake.Repo) {
				repo.Write("new.txt", "n\n")
				repo.Git("add", "new.txt")
				repo.Git("rm", "--quiet", "a.txt")
			},
			want: map[string]porcelain.Kind{"new.txt": porcelain.KindAdded, "a.txt": porcelain.KindDeleted},
		},
		{
			name: "wholly untracked directory is one entry",
			setup: func(repo *fake.Repo) {
				repo.Write("dir/one.txt", "1\n")
				repo.Write("dir/two.txt", "2\n")
			},
			want: map[string]porcelain.Kind{"dir/": porcelain.KindUntracked},
		},
		{
			name: "ignored directory is one entry",
			setup: func(repo *fake.Repo) {
				repo.Write(".gitignore", "build/\n")
				repo.Git("add", ".gitignore")
				repo.Write("build/out.bin", "x\n")
			},
			want: map[string]porcelain.Kind{".gitignore": porcelain.KindAdded, "build/": porcelain.KindIgnored},
		},
		{
			name: "non-ascii path is not quoted",
			setup: func(repo *fake.Repo) {
				repo.Write("café.txt", "c\n")
			},
			want: map[string]porcelain.Kind{"café.txt": porcelain.KindUntracked},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type settingCase struct {
	name    string
	setting string
	want    map[string]porcelain.Kind
}

func (tc settingCase) run(t *testing.T) {
	repo := fake.NewRepo(t)
	repo.Write(".gitignore", "node_modules/\n")
	repo.Git("add", ".gitignore")
	repo.Git("commit", "--quiet", "-m", "ignore")
	for i := range 20000 {
		repo.Write("node_modules/p"+strconv.Itoa(i%100)+"/f"+strconv.Itoa(i), "x\n")
	}
	repo.Write("venv/.gitignore", "*\n")
	repo.Write("venv/lib/one", "1\n")
	if tc.setting != "" {
		repo.Git("config", "status.showUntrackedFiles", tc.setting)
	}
	_, entries, err := status.ReadAll(status.New(status.NewExecGit(repo), &status.Notes{}), repo.Dir(), "")
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if got := entryKinds(entries); !maps.Equal(got, tc.want) {
		t.Fatalf("entries = %d %.300v, want %v", len(got), got, tc.want)
	}
}

func TestReadFollowsTheUntrackedSettingWithoutListingIgnoredFolders(t *testing.T) {
	whole := map[string]porcelain.Kind{"node_modules/": porcelain.KindIgnored, "venv/": porcelain.KindIgnored}
	every := map[string]porcelain.Kind{
		"node_modules/":   porcelain.KindIgnored,
		"venv/.gitignore": porcelain.KindIgnored,
		"venv/lib/":       porcelain.KindIgnored,
	}
	cases := []settingCase{
		{name: "unset", want: whole},
		{name: "normal", setting: "normal", want: whole},
		{name: "all", setting: "all", want: every},
		{name: "no", setting: "no", want: map[string]porcelain.Kind{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestReadCountsAgainstTheForkPoint(t *testing.T) {
	repo := fake.NewRepo(t)
	repo.Git("checkout", "--quiet", "-b", "feature")
	repo.Write("a.txt", "a\nb\nc\n")
	repo.Git("commit", "--quiet", "-am", "grow")
	reader := status.New(status.NewExecGit(repo), &status.Notes{})
	requireCounted(t, reader, repo.Dir(), 2)
	repo.Write("a.txt", "a\nb\n")
	requireCounted(t, reader, repo.Dir(), 1)
}

func requireCounted(
	t *testing.T,
	reader *status.Reader,
	dir string,
	added int,
) {
	t.Helper()
	snap, _, err := status.ReadAll(reader, dir, "main")
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	got := [...]any{snap.Added, snap.Deleted, snap.HasCommits, snap.Branch}
	if got != [...]any{added, 0, true, "feature"} {
		t.Fatalf("snapshot = %+v, want %d added", snap, added)
	}
}

func TestReadReportsUnmergedPathsAsConflicts(t *testing.T) {
	repo := fake.NewRepo(t)
	repo.Git("checkout", "--quiet", "-b", "other")
	repo.Write("a.txt", "other\n")
	repo.Git("commit", "--quiet", "-am", "other")
	repo.Git("checkout", "--quiet", "main")
	repo.Write("a.txt", "main\n")
	repo.Git("commit", "--quiet", "-am", "main")
	child, err := repo.Process().Run(process.Command{Template: "git", Args: []string{"merge", "other"}, Cwd: repo.Dir()})
	if err != nil {
		t.Fatalf("merge: %v", err)
	}
	if exit, _ := child.Wait(); exit == 0 {
		t.Fatalf("merge did not conflict")
	}
	_, entries, err := status.ReadAll(status.New(status.NewExecGit(repo), &status.Notes{}), repo.Dir(), "")
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	want := map[string]porcelain.Entry{"a.txt": {Path: "a.txt", Kind: porcelain.KindModified, Conflicted: true}}
	if !maps.Equal(entries, want) {
		t.Fatalf("entries = %+v, want %+v", entries, want)
	}
}

func TestReadReportsUpstream(t *testing.T) {
	remote := fake.NewRepo(t)
	clone := fake.NewRepo(t)
	clone.Git("remote", "add", "origin", remote.Dir())
	clone.Git("fetch", "--quiet", "origin")
	clone.Git("branch", "--set-upstream-to=origin/main", "main")
	snap, _, err := status.ReadAll(status.New(status.NewExecGit(clone), &status.Notes{}), clone.Dir(), "")
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if snap.Upstream != "origin/main" {
		t.Fatalf("snapshot = %+v", snap)
	}
}

type failureCase struct {
	name    string
	git     status.Git
	wantErr error
	wantExt bool
}

func (tc failureCase) run(t *testing.T) {
	_, _, err := status.ReadAll(status.New(tc.git, &status.Notes{}), "/repo", "main")
	var exit *cli.GitError
	if tc.wantExt {
		if !errors.As(err, &exit) || exit.Error() == "" {
			t.Fatalf("err = %v, want ExitError", err)
		}
		return
	}
	if !errors.Is(err, tc.wantErr) {
		t.Fatalf("err = %v, want %v", err, tc.wantErr)
	}
}

func TestReadFailures(t *testing.T) {
	failure := errors.New("spawn failed")
	cases := []failureCase{
		{name: "spawn failure", git: status.NewFailingGit(failure), wantErr: failure},
		{name: "unreadable config", git: status.NewScriptedGit(map[string]cli.Result{configKey: {Stderr: "fatal: bad config\n", ExitCode: 128}}), wantExt: true},
		{name: "status exits non-zero", git: status.NewScriptedGit(map[string]cli.Result{statusKey: {Stderr: "fatal: not a git repository\n", ExitCode: 128}}), wantExt: true},
		{name: "status without stderr reports stdout", git: status.NewScriptedGit(map[string]cli.Result{statusKey: {Stdout: "boom\n", ExitCode: 2}}), wantExt: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

const (
	configKey     = "config --get status.showUntrackedFiles"
	forkCommit    = "1111111111111111111111111111111111111111"
	originMainKey = "rev-list --count origin/main..HEAD"
	mainKey       = "rev-list --count main..HEAD"
	mergeBaseKey  = "merge-base origin/main HEAD"
	filesKey      = "diff --shortstat " + forkCommit + " --"
	commitsKey    = "diff --shortstat " + forkCommit + " HEAD --"
)

type totalsCase struct {
	name        string
	totals      cli.Result
	wantAdded   int
	wantDeleted int
}

func (tc totalsCase) run(t *testing.T) {
	reader := status.New(status.NewScriptedGit(map[string]cli.Result{
		statusKey:     porcelainOutput("# branch.head feature"),
		originMainKey: {Stdout: "2\n"},
		mergeBaseKey:  {Stdout: forkCommit + "\n"},
		commitsKey:    tc.totals,
	}), &status.Notes{})
	snap, _, err := status.ReadAll(reader, "/repo", "main")
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if snap.Added != tc.wantAdded || snap.Deleted != tc.wantDeleted {
		t.Fatalf("snapshot = %+v", snap)
	}
}

func TestReadCountsTheLinesOfTheWholeDiff(t *testing.T) {
	cases := []totalsCase{
		{
			name: "both", wantAdded: 107, wantDeleted: 12,
			totals: cli.Result{Stdout: " 3 files changed, 107 insertions(+), 12 deletions(-)\n"},
		},
		{name: "one line", totals: cli.Result{Stdout: " 1 file changed, 1 insertion(+)\n"}, wantAdded: 1},
		{name: "only removed", totals: cli.Result{Stdout: " 1 file changed, 1 deletion(-)\n"}, wantDeleted: 1},
		{name: "a changed mode", totals: cli.Result{Stdout: " 1 file changed, 0 insertions(+), 0 deletions(-)\n"}},
		{name: "nothing changed"},
		{name: "failing diff counts nothing", totals: cli.Result{ExitCode: 128}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type comparedCase struct {
	name      string
	record    string
	wantAdded int
}

func (tc comparedCase) run(t *testing.T) {
	reader := status.New(status.NewScriptedGit(map[string]cli.Result{
		statusKey:     porcelainOutput("# branch.head feature", tc.record),
		originMainKey: {Stdout: "2\n"},
		mergeBaseKey:  {Stdout: forkCommit + "\n"},
		commitsKey:    {Stdout: " 1 file changed, 5 insertions(+)\n"},
		filesKey:      {Stdout: " 1 file changed, 9 insertions(+)\n"},
	}), &status.Notes{})
	snap, _, err := status.ReadAll(reader, "/repo", "main")
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if snap.Added != tc.wantAdded {
		t.Fatalf("added = %d, want %d", snap.Added, tc.wantAdded)
	}
}

func TestReadOpensTheFilesOnlyForUncommittedChanges(t *testing.T) {
	const committed, onDisk = 5, 9
	cases := []comparedCase{
		{name: "nothing changed", record: "# branch.ab +0 -0", wantAdded: committed},
		{name: "a file git does not track", record: "? new.txt", wantAdded: committed},
		{name: "an ignored file", record: "! build/", wantAdded: committed},
		{name: "a changed file", record: "1 .M N... 100644 100644 100644 a b f.txt", wantAdded: onDisk},
		{name: "a renamed file", record: "2 R. N... 100644 100644 100644 a b R100 f.txt\x00g.txt", wantAdded: onDisk},
		{name: "a conflict", record: "u UU N... 100644 100644 100644 100644 a b c f.txt", wantAdded: onDisk},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

const statusKey = "status --porcelain=v2 --branch --ignored -z"

func porcelainOutput(records ...string) cli.Result {
	return cli.Result{Stdout: strings.Join(records, "\x00") + "\x00"}
}

type workCase struct {
	name    string
	setup   func(repo *fake.Repo)
	want    porcelain.Work
	changed bool
}

func (tc workCase) run(t *testing.T) {
	repo := fake.NewRepo(t)
	base := repo.Git("rev-parse", "HEAD")
	tc.setup(repo)
	reader := status.New(status.NewExecGit(repo), &status.Notes{})
	work, workErr := reader.Work(repo.Dir())
	changed, changedErr := reader.Changed(repo.Dir(), base)
	if err := errors.Join(workErr, changedErr); err != nil {
		t.Fatal(err)
	}
	if work != tc.want || changed != tc.changed {
		t.Fatalf("work = %+v, changed = %v; want %+v, %v", work, changed, tc.want, tc.changed)
	}
}

func TestWorkCountsEveryUncommittedFile(t *testing.T) {
	cases := []workCase{
		{name: "clean", setup: func(*fake.Repo) {}, want: porcelain.Work{Branch: "main"}},
		{
			name: "committed",
			setup: func(repo *fake.Repo) {
				repo.Write("a.txt", "b\n")
				repo.Git("commit", "--quiet", "-am", "b")
			},
			want: porcelain.Work{Branch: "main"}, changed: true,
		},
		{
			name: "every file of a new folder, whatever the user's git shows",
			setup: func(repo *fake.Repo) {
				repo.Git("config", "status.showUntrackedFiles", "no")
				repo.Write("a.txt", "b\n")
				repo.Write("dir/one.txt", "1\n")
				repo.Write("dir/two.txt", "2\n")
			},
			want: porcelain.Work{Branch: "main", Uncommitted: 3},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestWorkFailsWithWhatGitSaid(t *testing.T) {
	broken := map[string]cli.Result{
		"status --porcelain=v2 --branch --untracked-files=all -z": {Stderr: "fatal: no repository", ExitCode: 128},
		"diff --quiet base HEAD --":                               {Stderr: "fatal: bad base", ExitCode: 128},
	}
	reader := status.New(status.NewScriptedGit(broken), &status.Notes{})
	_, workErr := reader.Work("/repo")
	_, changedErr := reader.Changed("/repo", "base")
	if workErr == nil || !strings.Contains(workErr.Error(), "fatal: no repository") {
		t.Fatalf("work = %v", workErr)
	}
	if changedErr == nil || !strings.Contains(changedErr.Error(), "fatal: bad base") {
		t.Fatalf("changed = %v", changedErr)
	}
	spawn := errors.New("spawn failed")
	reader = status.New(status.NewFailingGit(spawn), &status.Notes{})
	_, workErr = reader.Work("/repo")
	_, changedErr = reader.Changed("/repo", "base")
	if !errors.Is(workErr, spawn) || !errors.Is(changedErr, spawn) {
		t.Fatalf("work = %v, changed = %v", workErr, changedErr)
	}
}
