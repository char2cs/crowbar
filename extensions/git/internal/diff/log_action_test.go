package diff_test

import (
	"encoding/json"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/diff"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

func TestLogActionServesThePages(t *testing.T) {
	cases := []actionCase{
		{name: "page", action: diff.ActionLog, values: `{"workspace":"ws-1","limit":1,"skip":0}`, want: `"message":"b.txt"`},
		{name: "defaults", action: diff.ActionLog, values: ``, want: `"hash"`},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestLogActionRepliesWithAJSONList(t *testing.T) {
	repo := fake.NewRepo(t)
	routes := diff.New(diff.NewExecGit(repo)).Actions(fixedRefs{}, &fixedSides{})
	result, err := routes[diff.ActionLog](guest.Call{CWD: repo.Dir()}, `{"limit":1}`)
	if err != nil {
		t.Fatalf("log: %v", err)
	}
	var commits []diff.Commit
	if err = json.Unmarshal([]byte(result.Value), &commits); err != nil || len(commits) != 1 {
		t.Fatalf("log value = %s (%v)", result.Value, err)
	}
}
