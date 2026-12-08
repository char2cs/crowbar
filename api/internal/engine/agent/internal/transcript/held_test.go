package transcript_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

func TestHeld_FramesHeldBeyondTheBoundAreNeverDrainedTwice(
	t *testing.T,
) {
	f := apiChild(t)
	for i := range 3 {
		f.api(t, childTool(fmt.Sprintf("c%d", i)))
	}

	f.api(t, spawnOn(model.HookToolPost, "child"))
	f.api(t, spawnOn(model.HookToolPost, "child"))

	assert.Equal(t, []string{"c0", "c1", "c2"}, childToolIDs(t, f), "each held frame is claimed once, in arrival order")
}

func TestHeld_ARunnersFramesAreReleasedWithoutTouchingAnothersRunner(
	t *testing.T,
) {
	f := apiChild(t)
	f.api(t, childTool("c1"))

	f.ingest.Retire(t.Context(), testChat, "another-runner")
	assert.Zero(t, f.unclaimedCount(t))

	f.ingest.Retire(t.Context(), testChat, testRunner)
	assert.Equal(t, 1, f.unclaimedCount(t))
}

func TestHeld_AForgottenChatReleasesItsHeldFramesSilently(
	t *testing.T,
) {
	f := apiChild(t)
	f.api(t, childTool("c1"))

	f.ingest.ForgetChat(testChat)
	f.api(t, spawnOn(model.HookToolPost, "child"))

	assert.Empty(t, childToolIDs(t, f))
	assert.Zero(t, f.unclaimedCount(t))
}
