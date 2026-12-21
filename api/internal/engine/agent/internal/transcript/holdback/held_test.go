package holdback_test

import (
	"fmt"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/draftfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/ingestfix"
)

func TestHeld_FramesHeldBeyondTheBoundAreNeverDrainedTwice(
	t *testing.T,
) {
	f := ingestfix.ApiChild(t)
	for i := range 3 {
		f.Api(t, ingestfix.ChildTool(fmt.Sprintf("c%d", i)))
	}

	f.Api(t, ingestfix.SpawnOn(canonical.HookToolPost, "child"))
	f.Api(t, ingestfix.SpawnOn(canonical.HookToolPost, "child"))

	assert.Equal(t, []string{"c0", "c1", "c2"}, ingestfix.ChildToolIDs(t, f), "each held frame is claimed once, in arrival order")
}

func TestHeld_ARunnersFramesAreReleasedWithoutTouchingAnothersRunner(
	t *testing.T,
) {
	f := ingestfix.ApiChild(t)
	f.Api(t, ingestfix.ChildTool("c1"))

	f.Ingest.Retire(t.Context(), draftfix.TestChat, "another-runner")
	assert.Zero(t, f.UnclaimedCount(t))

	f.Ingest.Retire(t.Context(), draftfix.TestChat, draftfix.TestRunner)
	assert.Equal(t, 1, f.UnclaimedCount(t))
}

func TestHeld_AForgottenChatReleasesItsHeldFramesSilently(
	t *testing.T,
) {
	f := ingestfix.ApiChild(t)
	f.Api(t, ingestfix.ChildTool("c1"))

	f.Ingest.ForgetChat(draftfix.TestChat)
	f.Api(t, ingestfix.SpawnOn(canonical.HookToolPost, "child"))

	assert.Empty(t, ingestfix.ChildToolIDs(t, f))
	assert.Zero(t, f.UnclaimedCount(t))
}
