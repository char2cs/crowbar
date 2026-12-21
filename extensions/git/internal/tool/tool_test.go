package tool_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/tool"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/invoke"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/port"
)

func TestActionsOfferTheScopeAction(t *testing.T) {
	actions := tool.New(port.Deps{}).Actions()
	if _, offered := actions[invoke.ActionScope]; !offered {
		t.Fatalf("actions = %v, want %q", actions, invoke.ActionScope)
	}
}
