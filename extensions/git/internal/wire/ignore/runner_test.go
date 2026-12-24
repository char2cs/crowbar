package ignore_test

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli/port"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/ignore"
	listing "github.com/char2cs/crowbar/extensions/git/internal/ignore/listing"
	"github.com/char2cs/crowbar/extensions/git/internal/status/porcelain"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/ignore"
)

type git struct {
	result  cli.Result
	failure error
	dir     string
	args    []string
}

func (g *git) Run(
	dir string,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	g.dir, g.args = dir, args
	return g.result, g.failure
}

func TestRunnerReturnsStdoutOfASuccessfulRun(t *testing.T) {
	source := &git{result: cli.Result{Stdout: "dist/\n"}}
	stdout, err := wire.NewRunner(source).Run("/r", "ls-files", "--others")
	if err != nil || stdout != "dist/\n" {
		t.Fatalf("stdout = %q err = %v", stdout, err)
	}
	if source.dir != "/r" || !reflect.DeepEqual(source.args, []string{"ls-files", "--others"}) {
		t.Fatalf("ran %v in %q", source.args, source.dir)
	}
}

type runFailureCase struct {
	name   string
	source *git
	cause  error
}

func (tc runFailureCase) run(t *testing.T) {
	stdout, err := wire.NewRunner(tc.source).Run("/r", "ls-files")
	var failed *cli.GitError
	matched := errors.Is(err, tc.cause) || errors.As(err, &failed)
	if stdout != "" || !matched {
		t.Fatalf("stdout = %q err = %v", stdout, err)
	}
}

func TestRunnerFailsOnRunnerErrorAndNonZeroExit(t *testing.T) {
	boom := errors.New("boom")
	cases := []runFailureCase{
		{"runner error", &git{failure: boom}, boom},
		{"exit code", &git{result: cli.Result{ExitCode: 128, Stderr: "fatal"}}, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type checkoutCase struct {
	name    string
	arrange func(t *testing.T, root string)
	hidden  []string
	shown   []string
}

func (tc checkoutCase) run(t *testing.T) {
	root := t.TempDir()
	command(t, root, "init", "-q", "-b", "main")
	tc.arrange(t, root)
	source := repoFolders()
	syncer := ignore.New(wire.NewDeps(wire.Ports{
		Index:       source,
		Pusher:      source,
		Files:       realFiles{},
		Git:         realGit{},
		Decorations: (&screen{}).imports(),
	}))
	checkout := listing.Checkout{Key: "repo:/r", Root: root, Kind: listing.KindRepo, BadgeKey: "repo:/r"}
	for _, entry := range porcelain.ParseStatus(command(t, root, "status", "--porcelain=v2", "--ignored", "-z")).Entries {
		switch entry.Kind {
		case porcelain.KindIgnored:
			checkout.IgnoredEntries = append(checkout.IgnoredEntries, entry.Path)
		case porcelain.KindUntracked:
			checkout.UntrackedEntries = append(checkout.UntrackedEntries, entry.Path)
		case porcelain.KindModified, porcelain.KindAdded, porcelain.KindDeleted, porcelain.KindRenamed:
		}
	}

	if err := syncer.Sync("space", checkout); err != nil {
		t.Fatalf("sync: %v", err)
	}

	pushed := source.pushed[0].patterns
	for _, pattern := range tc.hidden {
		if !slices.Contains(pushed, pattern) {
			t.Errorf("%q is not pushed: %q", pattern, pushed)
		}
	}
	for _, name := range tc.shown {
		if slices.ContainsFunc(pushed, func(pattern string) bool { return strings.Contains(pattern, name) }) {
			t.Errorf("%q is named by a pattern: %q", name, pushed)
		}
	}
}

func write(
	t *testing.T,
	root string,
	name string,
	content string,
) {
	t.Helper()
	target := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func command(
	t *testing.T,
	root string,
	args ...string,
) string {
	t.Helper()
	identity := []string{"-c", "user.name=t", "-c", "user.email=t@example.invalid", "-c", "protocol.file.allow=always"}
	result, err := realGit{}.Run(root, append(identity, args...)...)
	if err != nil || result.ExitCode != 0 {
		t.Fatalf("git %v: %v %s", args, err, result.Stderr)
	}
	return result.Stdout
}

func commitAll(
	t *testing.T,
	root string,
) {
	t.Helper()
	command(t, root, "add", "-A")
	command(t, root, "commit", "-qm", "c")
}

type realGit struct{}

func (realGit) Run(
	dir string,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	var stdout, stderr strings.Builder
	run := exec.Command("git", append([]string{"-C", dir}, args...)...)
	run.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
	run.Stdout, run.Stderr = &stdout, &stderr
	err = run.Run()
	var failed *exec.ExitError
	if errors.As(err, &failed) {
		return cli.Result{Stderr: stderr.String(), ExitCode: failed.ExitCode()}, nil
	}
	return cli.Result{Stdout: stdout.String()}, err
}

type realFiles struct{ disk }

func (realFiles) ReadFile(path string) (
	content []byte,
	err error,
) {
	content, err = os.ReadFile(path)
	return content, unfound(err)
}

func (realFiles) Stat(path string) (
	item port.Entry,
	err error,
) {
	_, err = os.Stat(path)
	return port.Entry{}, unfound(err)
}

func unfound(err error) error {
	if errors.Is(err, fs.ErrNotExist) {
		return problem.Error{Kind: problem.KindNotFound, Message: err.Error()}
	}
	return err
}

func TestSyncOverARealCheckout(t *testing.T) {
	cases := []checkoutCase{
		{
			name: "a folder that only holds ignored files stays visible",
			arrange: func(t *testing.T, root string) {
				write(t, root, ".gitignore", "*.log\n")
				write(t, root, "logs/a.log", "")
				commitAll(t, root)
			},
			hidden: []string{"*.log"},
			shown:  []string{"logs"},
		},
		{
			name: "a folder that ignores itself keeps its files out",
			arrange: func(t *testing.T, root string) {
				write(t, root, "scratch/loose.txt", "")
				write(t, root, "scratch/venv/.gitignore", "*\n")
				write(t, root, "scratch/venv/x", "")
			},
			hidden: []string{"/scratch/venv/**/*"},
		},
		{
			name: "a submodule keeps its ignore files",
			arrange: func(t *testing.T, root string) {
				library := t.TempDir()
				command(t, library, "init", "-q", "-b", "main")
				write(t, library, "deep/.gitignore", "out/\n")
				write(t, library, ".gitignore", "*.tmp\n")
				commitAll(t, library)
				command(t, root, "submodule", "add", "-q", library, "lib")
				commitAll(t, root)
			},
			hidden: []string{"/lib/**/*.tmp", "/lib/deep/**/out/"},
		},
		{
			name: "an untracked repository inside keeps its ignore files",
			arrange: func(t *testing.T, root string) {
				write(t, root, "nested/.gitignore", "build/\n")
				write(t, root, "nested/sub/.gitignore", "*.o\n")
				command(t, filepath.Join(root, "nested"), "init", "-q", "-b", "main")
			},
			hidden: []string{"/nested/**/build/", "/nested/sub/**/*.o"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
