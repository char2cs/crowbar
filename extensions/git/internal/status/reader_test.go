package status_test

import (
	"errors"
	"maps"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/status"
	"github.com/char2cs/crowbar/extensions/git/internal/status/porcelain"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/process"
)

func entryKinds(snap porcelain.Snapshot) (kinds map[string]porcelain.Kind) {
	kinds = map[string]porcelain.Kind{}
	for _, entry := range snap.Entries {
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
	snap, err := status.New(status.NewExecGit(repo), &status.Notes{}).Read(repo.Dir(), "")
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if got := entryKinds(snap); !maps.Equal(got, tc.want) {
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
	snap, err := status.New(status.NewExecGit(repo), &status.Notes{}).Read(repo.Dir(), "")
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if got := entryKinds(snap); !maps.Equal(got, tc.want) {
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
	repo.Write("a.txt", "a\nb\n")
	snap, err := status.New(status.NewExecGit(repo), &status.Notes{}).Read(repo.Dir(), "main")
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	got := [...]any{snap.Added, snap.Deleted, snap.HasCommits, snap.Branch}
	if got != [...]any{1, 0, true, "feature"} {
		t.Fatalf("snapshot = %+v", snap)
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
	snap, err := status.New(status.NewExecGit(repo), &status.Notes{}).Read(repo.Dir(), "")
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if !slices.Equal(snap.Conflicts, []string{"a.txt"}) || entryKinds(snap)["a.txt"] != porcelain.KindModified {
		t.Fatalf("snapshot = %+v", snap)
	}
}

func TestReadReportsUpstream(t *testing.T) {
	remote := fake.NewRepo(t)
	clone := fake.NewRepo(t)
	clone.Git("remote", "add", "origin", remote.Dir())
	clone.Git("fetch", "--quiet", "origin")
	clone.Git("branch", "--set-upstream-to=origin/main", "main")
	snap, err := status.New(status.NewExecGit(clone), &status.Notes{}).Read(clone.Dir(), "")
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
	_, err := status.New(tc.git, &status.Notes{}).Read("/repo", "main")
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
	numstatKey    = "diff --numstat " + forkCommit
)

type numstatCase struct {
	name        string
	numstat     cli.Result
	wantAdded   int
	wantDeleted int
}

func (tc numstatCase) run(t *testing.T) {
	reader := status.New(status.NewScriptedGit(map[string]cli.Result{
		statusKey:     porcelainOutput("# branch.head feature"),
		originMainKey: {Stdout: "2\n"},
		mergeBaseKey:  {Stdout: forkCommit + "\n"},
		numstatKey:    tc.numstat,
	}), &status.Notes{})
	snap, err := reader.Read("/repo", "main")
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if snap.Added != tc.wantAdded || snap.Deleted != tc.wantDeleted {
		t.Fatalf("snapshot = %+v", snap)
	}
}

func TestReadSumsNumstat(t *testing.T) {
	cases := []numstatCase{
		{name: "sums every file", numstat: cli.Result{Stdout: "3\t1\ta.txt\n4\t0\tb.txt\n"}, wantAdded: 7, wantDeleted: 1},
		{name: "binary files count nothing", numstat: cli.Result{Stdout: "-\t-\timg.png\n2\t2\tc.txt\n"}, wantAdded: 2, wantDeleted: 2},
		{name: "short lines are skipped", numstat: cli.Result{Stdout: "garbage\n\n"}},
		{name: "failing diff counts nothing", numstat: cli.Result{ExitCode: 128}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

const statusKey = "status --porcelain=v2 --branch --ignored -z"

func porcelainOutput(records ...string) cli.Result {
	return cli.Result{Stdout: strings.Join(records, "\x00") + "\x00"}
}
