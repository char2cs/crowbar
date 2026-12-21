package cache_test

import (
	"strconv"
	"testing"
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/expect"

	"github.com/char2cs/crowbar/extensions/git/internal/forge/double"
)

func TestCacheEvictsExpiredEntriesBeforeResetting(t *testing.T) {
	r := double.NewRig()
	r.GithubSignedIn()
	for i := range 200 {
		r.Forge.Capability("/old/" + strconv.Itoa(i))
	}
	r.Clock.Advance(6 * time.Minute)
	for i := range 200 {
		r.Forge.Capability("/new/" + strconv.Itoa(i))
	}
	before := r.Exec.Count(double.RemoteCall)
	r.Forge.Capability("/new/0")
	expect.Equal(t, r.Exec.Count(double.RemoteCall), before)
}

func TestCacheResetsWhenFullOfLiveEntries(t *testing.T) {
	r := double.NewRig()
	r.GithubSignedIn()
	for i := range 300 {
		r.Forge.Capability("/live/" + strconv.Itoa(i))
	}
	before := r.Exec.Count(double.RemoteCall)
	r.Forge.Capability("/live/299")
	expect.Equal(t, r.Exec.Count(double.RemoteCall), before)
	r.Forge.Capability("/live/0")
	expect.Equal(t, r.Exec.Count(double.RemoteCall), before+1)
}
