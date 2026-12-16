package nogitrule_test

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/allowlist"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/findingtest"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/nogitrule"
)

const suffix = "; git belongs to extensions/git"

func TestRun(t *testing.T) {
	root := filepath.Join("testdata", "api")
	allowed, err := allowlist.Parse("internal/thread/terms.go OwnsWorkspace\n")
	if err != nil {
		t.Fatal(err)
	}
	findings, err := nogitrule.Run([]string{root}, allowed)
	if err != nil {
		t.Fatal(err)
	}
	got := findingtest.Lines(findings, root)
	want := []string{
		"internal/thread/terms.go:4  rule 17  identifier OpenPullRequest names the git concept PullRequest" + suffix,
		"internal/thread/terms.go:5  rule 17  identifier ForkParentName names the git concept ForkParent" + suffix,
		"internal/thread/terms.go:6  rule 17  identifier RepoIDValue names the git concept RepoID" + suffix,
		"internal/thread/terms.go:7  rule 17  identifier PRUrlValue names the git concept PRUrl" + suffix,
		"internal/thread/terms.go:8  rule 17  identifier WorkspaceIDs names the git concept WorkspaceID" + suffix,
		"internal/thread/terms.go:9  rule 17  identifier Worktrees names the git concept Worktree" + suffix,
		"internal/thread/thread.go:4  rule 17  import example.com/api/internal/engine/git reaches the git engine" + suffix,
		"internal/thread/thread.go:8  rule 17  identifier Branch names the git concept Branch" + suffix,
		"internal/thread/thread.go:12  rule 17  identifier Rebase names the git concept Rebase" + suffix,
		"internal/thread/thread.go:15  rule 17  identifier Branch names the git concept Branch" + suffix,
	}
	if !slices.Equal(got, want) {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestRunWithoutAllowanceReportsOwnsWorkspace(t *testing.T) {
	root := filepath.Join("testdata", "api")
	allowed, err := allowlist.Parse("")
	if err != nil {
		t.Fatal(err)
	}
	findings, err := nogitrule.Run([]string{root}, allowed)
	if err != nil {
		t.Fatal(err)
	}
	lines := findingtest.Lines(findings, root)
	want := "internal/thread/terms.go:10  rule 17  identifier OwnsWorkspace names the git concept OwnsWorkspace" + suffix
	if !slices.Contains(lines, want) {
		t.Errorf("no line %q in %v", want, lines)
	}
}

func TestRunMissingInternalDirectory(t *testing.T) {
	allowed, err := allowlist.Parse("")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := nogitrule.Run([]string{filepath.Join("testdata", "absent")}, allowed); err == nil {
		t.Error("expected error")
	}
}

func TestRunShellSources(t *testing.T) {
	root := filepath.Join("testdata", "shell")
	allowed, err := allowlist.Parse("web/src/view.tsx PRUrlValue\n")
	if err != nil {
		t.Fatal(err)
	}
	findings, err := nogitrule.Run([]string{root}, allowed)
	if err != nil {
		t.Fatal(err)
	}
	got := findingtest.Lines(findings, root)
	want := []string{
		"crates/layout/src/lib.rs:2  rule 17  identifier Branch names the git concept Branch" + suffix,
		"crates/layout/src/lib.rs:11  rule 17  identifier ForkParentName names the git concept ForkParent" + suffix,
		"crates/layout/src/lib.rs:12  rule 17  identifier ForkParentName names the git concept ForkParent" + suffix,
		"web/src/view.ts:3  rule 17  identifier BranchName names the git concept Branch" + suffix,
		"web/src/view.ts:6  rule 17  identifier RepoIDValue names the git concept RepoID" + suffix,
	}
	if !slices.Equal(got, want) {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}
