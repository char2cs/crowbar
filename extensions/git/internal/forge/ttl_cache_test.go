package forge_test

import (
	"strconv"
	"testing"
	"time"
)

func TestCacheEvictsExpiredEntriesBeforeResetting(t *testing.T) {
	r := newRig()
	r.githubSignedIn()
	for i := range 200 {
		r.forge.Capability("/old/" + strconv.Itoa(i))
	}
	r.clock.advance(6 * time.Minute)
	for i := range 200 {
		r.forge.Capability("/new/" + strconv.Itoa(i))
	}
	before := r.exec.count(remoteCall)
	r.forge.Capability("/new/0")
	requireEqual(t, r.exec.count(remoteCall), before)
}

func TestCacheResetsWhenFullOfLiveEntries(t *testing.T) {
	r := newRig()
	r.githubSignedIn()
	for i := range 300 {
		r.forge.Capability("/live/" + strconv.Itoa(i))
	}
	before := r.exec.count(remoteCall)
	r.forge.Capability("/live/299")
	requireEqual(t, r.exec.count(remoteCall), before)
	r.forge.Capability("/live/0")
	requireEqual(t, r.exec.count(remoteCall), before+1)
}
