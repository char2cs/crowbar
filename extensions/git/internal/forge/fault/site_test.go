package fault_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/fault"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/expect"
)

func TestSitesNameTheirProgram(t *testing.T) {
	expect.Equal(t, fault.GitHub(), fault.Site{Name: "GitHub", Tool: "gh"})
	expect.Equal(t, fault.GitLab(), fault.Site{Name: "GitLab", Tool: "glab"})
}
