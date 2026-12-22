package request_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/request"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

func TestItemID(t *testing.T) {
	assert.Equal(t, "git/git.new-thread", request.ItemID(request.Footer{Ext: "git", Submit: "git.new-thread"}))
}

func TestOthers(t *testing.T) {
	declared := []extension.ID{"git", "docs"}
	footer := []request.Footer{{Ext: "docs"}, {Ext: "lint"}, {Ext: "git"}}

	got := request.Others(declared, footer, "git")

	assert.Equal(t, []extension.ID{"docs", "lint"}, got)
}
