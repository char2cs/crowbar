package coverage_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/coverage"
	"github.com/char2cs/crowbar/api/tests/extkit/fake/fixture"
)

func TestCoverageNamesEverySurfaceOfAnEmptySample(t *testing.T) {
	sample := fixture.WriteSample(t, "id: empty\nversion: 1.0.0\n", "", "")
	err := coverage.Coverage(fixture.FullWit(t), []string{sample})
	require.ErrorIs(t, err, coverage.ErrUncovered)
	for _, name := range []string{
		"folder style and state", "owned folders", "storage", "row.subtitle", "row.badges", "thread-header.chips",
		"thread.notices", "row.actions hover", "row.actions context menu", "space.actions", "composer.actions",
		"modals", "constraints", "new-thread.footer", "attachment-types", "block-renderers", "sidebars", "ide-tabs",
		"views for folder", "views for thread", "commands", "keybindings", "settings", "agent tools",
		"events subscribed", "events emitted", "interop provides", "interop uses", "page requests",
		"shell menu from a page",
	} {
		require.ErrorContains(t, err, "surface "+name)
	}
}
