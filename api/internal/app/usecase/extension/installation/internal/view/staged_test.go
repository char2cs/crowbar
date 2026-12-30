package view_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/model/extensionview"
	"github.com/char2cs/crowbar/api/internal/app/usecase/extension/installation/internal/view"
	"github.com/char2cs/crowbar/api/internal/domain/extension/notice"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func TestStagedListsOnlyWhatIsNew(t *testing.T) {
	t.Parallel()
	current := registry.Entry{}
	current.Contributions.Decorations = []string{"badge"}
	current.Contributions.Tools = []registry.Tool{{Name: "demo_run", Description: "Runs demo"}}
	next := registry.Entry{}
	next.Contributions.Decorations = []string{"badge", "chip"}
	next.Contributions.Tools = []registry.Tool{
		{Name: "demo_run", Description: "Runs demo"},
		{Name: "demo_stop", Description: "Stops demo"},
	}
	review := notice.Review[registry.Entry]{
		Version:  "2.0.0",
		Entry:    next,
		Current:  current,
		Grants:   []string{"net:other.org"},
		Commands: []string{"forge"},
		Tools:    []string{"demo_stop"},
		Digest:   "abc",
	}

	got := view.Staged(review)

	assert.Equal(t, &extensionview.StagedView{
		Version:   "2.0.0",
		Adds:      []extensionview.Add{{Kind: "decoration", Title: "chip"}},
		Tools:     []extensionview.Tool{{Name: "demo_stop", Description: "Stops demo"}},
		Grants:    []string{"net:other.org"},
		Templates: []string{"forge"},
		Review:    "abc",
	}, got)
}
