package app_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/app"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
)

func TestCoreRunsGitThroughTheProcessTable(t *testing.T) {
	repo := fake.NewRepo(t)
	host := fake.NewHost(t.TempDir())
	result, err := app.CoreGit(importsOver(host, repo), repo.Dir(), "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		t.Fatalf("git: %v", err)
	}
	if result.ExitCode != 0 || result.Stdout != "main\n" {
		t.Fatalf("result = %+v", result)
	}
}
