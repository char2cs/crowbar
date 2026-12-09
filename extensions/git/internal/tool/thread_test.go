package tool_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/tool"
)

func TestOnlyUnresolvedThreadsEndedByTheUserNeedAttention(t *testing.T) {
	user := tool.Message{Body: "u"}
	agent := tool.Message{Body: "a", IsAgent: true}
	tests := []struct {
		name    string
		thread  tool.Thread
		waiting bool
	}{
		{"user last", tool.Thread{ID: "t", Messages: []tool.Message{user}}, true},
		{"agent last", tool.Thread{ID: "t", Messages: []tool.Message{user, agent}}, false},
		{"user replied after agent", tool.Thread{ID: "t", Messages: []tool.Message{agent, user}}, true},
		{"resolved", tool.Thread{ID: "t", IsResolved: true, Messages: []tool.Message{user}}, false},
		{"no messages", tool.Thread{ID: "t"}, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			built := newRig()
			built.threads.threads = []tool.Thread{tc.thread}
			outcome, err := built.call(tool.NameWaitComments, `{}`)
			equal(t, nil, err)
			equal(t, tc.waiting, outcome.WaitID == "")
			equal(t, tc.waiting, strings.Contains(outcome.Result.Text, "1 review thread needs your attention."))
		})
	}
}
