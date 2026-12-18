package spy

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
)

func OwnedFixture(
	t *testing.T,
) ledger.Aggregate {
	t.Helper()
	owner := ExtensionOwner(t, "git")
	repo := OwnedFolder(t, "repo", NoParent, owner, RepoKey)
	repo.Path = "/src/crowbar"
	return WithIgnore(Seeded(t, repo), "repo", "build/", "!/.git/")
}

func WithIgnore(
	aggregate ledger.Aggregate,
	id string,
	patterns ...string,
) ledger.Aggregate {
	aggregate.Ignore = map[string][]string{id: patterns}
	return aggregate
}
