package branchout_test

import (
	"encoding/json"
	"testing"
)

func TestCutReturnsTheNoteForTheMoveReminder(t *testing.T) {
	r := newRig(t)
	r.queue()
	fork := r.head()
	result, err := r.service.Cut(r.call(), cutValues)
	if err != nil {
		t.Fatalf("Cut: %v", err)
	}
	var value struct {
		Note string `json:"note"`
	}
	if err = json.Unmarshal([]byte(result.Value), &value); err != nil {
		t.Fatalf("decode %q: %v", result.Value, err)
	}
	requireEqual(t, value.Note, "You are on branch feat, which starts from commit "+fork+". This branch is yours: "+
		"if its name does not say what the work is, rename it with set_branch_name to a short descriptive one.")
	requireEqual(t, result.Then == nil, true)
}
