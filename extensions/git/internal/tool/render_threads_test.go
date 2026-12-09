package tool_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/tool"
)

const header = "id  file:lines  side  state  messages\n"

func TestThreadsRenderLikeDevelop(t *testing.T) {
	long := strings.Repeat("x", 250)
	tests := []struct {
		name   string
		thread tool.Thread
		want   string
	}{
		{
			"user message",
			tool.Thread{ID: "t1", FilePath: "a.go", StartLine: 3, EndLine: 4, Side: tool.SideLeft, Messages: []tool.Message{{Body: "fix"}}},
			header + "t1  a.go:3-4  left  unresolved  1\n    user: fix\n",
		},
		{
			"resolved agent reply",
			tool.Thread{ID: "t2", FilePath: "b.go", StartLine: 1, EndLine: 1, Side: tool.SideRight, IsResolved: true, Messages: []tool.Message{{Author: "claude", IsAgent: true, Body: "done"}}},
			header + "t2  b.go:1-1  right  resolved  1\n    claude (agent): done\n",
		},
		{
			"general comment",
			tool.Thread{ID: "t3", Messages: []tool.Message{{Author: "ada", Body: "overall"}}},
			header + "t3  general comment  -  unresolved  1\n    ada: overall\n",
		},
		{
			"multi-line body is indented",
			tool.Thread{ID: "t4", FilePath: "a.go", StartLine: 1, EndLine: 1, Side: tool.SideRight, Messages: []tool.Message{{Body: "one\r\ntwo\rthree"}}},
			header + "t4  a.go:1-1  right  unresolved  1\n    user: one\n      two\n      three\n",
		},
		{
			"long body is shortened",
			tool.Thread{ID: "t5", FilePath: "a.go", StartLine: 1, EndLine: 1, Side: tool.SideRight, Messages: []tool.Message{{Body: long}}},
			header + "t5  a.go:1-1  right  unresolved  1\n    user: " + strings.Repeat("x", 200) + "… [shortened; 50 characters not shown]\n",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			built := newRig()
			built.threads.threads = []tool.Thread{tc.thread}
			got := built.text(t, tool.NameList, `{"includeResolved":true}`)
			equal(t, "Showing all 1 threads.\n"+tc.want, got)
		})
	}
}

func TestListCapsMiddleRepliesButFullViewShowsAll(t *testing.T) {
	messages := make([]tool.Message, 0, 6)
	for _, body := range []string{"m0", "m1", "m2", "m3", "m4", "m5"} {
		messages = append(messages, tool.Message{Body: body})
	}
	built := newRig()
	built.threads.threads = []tool.Thread{{ID: "t1", FilePath: "a.go", StartLine: 1, EndLine: 1, Side: tool.SideRight, Messages: messages}}
	listing := built.text(t, tool.NameList, `{}`)
	equal(t, "Showing all 1 threads.\n"+header+
		"t1  a.go:1-1  right  unresolved  6\n"+
		"    ... 2 middle replies not shown (root + 3 most recent below); call list_review_threads with threadId=t1 for every message\n"+
		"    user: m0\n    user: m3\n    user: m4\n    user: m5\n", listing)
	full := built.text(t, tool.NameList, `{"threadId":"t1"}`)
	equal(t, "Showing thread t1 in full: 6 messages.\n"+header+
		"t1  a.go:1-1  right  unresolved  6\n"+
		"    user: m0\n    user: m1\n    user: m2\n    user: m3\n    user: m4\n    user: m5\n", full)
}
