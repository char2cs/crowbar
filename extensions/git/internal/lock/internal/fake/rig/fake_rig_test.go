package rig_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/fake/rig"
)

func TestFakeRigExposesWhatTheServiceRecorded(t *testing.T) {
	r := rig.New(t)
	rig.RequireNoError(t, rig.Protect(r.Service()))
	rig.RequireEqual(t, len(r.ActionIDs()) > 0, true)
	rig.RequireEqual(t, len(r.Rules()) > 0, true)
	rig.RequireEqual(t, r.Stored() != "", true)
}
