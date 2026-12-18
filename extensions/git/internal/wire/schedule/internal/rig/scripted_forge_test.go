package rig

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/schedule"
)

func TestScriptedForgeReturnsTheScriptedPullOrError(t *testing.T) {
	pull := &schedule.PullRequest{Status: "open"}
	forge := &scriptedForge{Pulls: map[string]*schedule.PullRequest{"feat": pull}}
	got, err := forge.PollOnView("", "feat")
	if err != nil || got != pull {
		t.Fatalf("PollOnView = %v, %v", got, err)
	}
	forge.Err = errors.New("offline")
	if _, err = forge.PollOnView("", "feat"); err == nil {
		t.Fatal("scripted error not returned")
	}
}
