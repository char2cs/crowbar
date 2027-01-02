package dialog_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/branchout/dialog"
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/repository"
)

func TestChoicesKeepTheOrderOfTheRepositories(t *testing.T) {
	got := dialog.ChoicesOf(repository.Held{{Key: "repo:/web", Label: "web"}, {Key: "repo:/app", Label: "app"}})
	want := []dialog.Choice{{Key: "repo:/web", Label: "web"}, {Key: "repo:/app", Label: "app"}}
	if !slices.Equal(got, want) {
		t.Fatalf("ChoicesOf = %+v, want %+v", got, want)
	}
}
