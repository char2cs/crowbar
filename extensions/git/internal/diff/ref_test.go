package diff_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/diff"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
)

func readFiles(
	reader *diff.Reader,
	dir string,
	ref string,
) error {
	_, err := reader.Files(dir, ref)
	return err
}

func readRangeFiles(
	reader *diff.Reader,
	dir string,
	ref string,
) error {
	_, err := reader.RangeFiles(dir, ref)
	return err
}

func readOutline(
	reader *diff.Reader,
	dir string,
	ref string,
) error {
	_, err := reader.Outline(dir, ref)
	return err
}

func readRangeOutline(
	reader *diff.Reader,
	dir string,
	ref string,
) error {
	_, err := reader.RangeOutline(dir, ref)
	return err
}

func readPatch(
	reader *diff.Reader,
	dir string,
	ref string,
) error {
	_, err := reader.Patch(dir, ref, "a.txt", 0)
	return err
}

type read func(
	reader *diff.Reader,
	dir string,
	ref string,
) error

type namedRead struct {
	name string
	read read
}

func namedReads() []namedRead {
	return []namedRead{
		{name: "files", read: readFiles},
		{name: "range files", read: readRangeFiles},
		{name: "outline", read: readOutline},
		{name: "range outline", read: readRangeOutline},
		{name: "patch", read: readPatch},
	}
}

type unusableRefCase struct {
	name string
	read read
	ref  string
}

func unusableRefCases() (cases []unusableRefCase) {
	refs := map[string]string{"empty": "", "option": "--output=/tmp/x"}
	for _, named := range namedReads() {
		for label, ref := range refs {
			cases = append(cases, unusableRefCase{name: named.name + " " + label, read: named.read, ref: ref})
		}
	}
	return cases
}

func (tc unusableRefCase) run(t *testing.T) {
	git := diff.NewFixedGit(cli.Result{})
	var invalid diff.InvalidError
	if err := tc.read(diff.New(git), "/repo", tc.ref); !errors.As(err, &invalid) {
		t.Fatalf("error = %v, want an invalid error", err)
	}
	if len(git.Calls()) != 0 {
		t.Fatalf("git ran for an unusable ref: %v", git.Calls())
	}
}

func TestReadsRefuseAnUnusableRef(t *testing.T) {
	for _, tc := range unusableRefCases() {
		t.Run(tc.name, tc.run)
	}
}

func (tc namedRead) runOnRepository(t *testing.T) {
	repo := fake.NewRepo(t)
	var failure *cli.GitError
	if err := tc.read(diff.New(diff.NewExecGit(repo)), repo.Dir(), "no-such-ref"); !errors.As(err, &failure) {
		t.Fatalf("error = %v, want a git error", err)
	}
}

func TestReadsReportGitFailures(t *testing.T) {
	for _, tc := range namedReads() {
		t.Run(tc.name, tc.runOnRepository)
	}
}

func (tc namedRead) runBroken(t *testing.T) {
	broken := diff.NewBrokenGit(errors.New("spawn failed"))
	if err := tc.read(diff.New(broken), "/repo", "base"); err == nil {
		t.Fatal("read succeeded on a failing process")
	}
}

func TestReadsReportProcessFailures(t *testing.T) {
	for _, tc := range namedReads() {
		t.Run(tc.name, tc.runBroken)
	}
}
