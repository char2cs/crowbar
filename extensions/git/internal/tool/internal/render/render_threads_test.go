package render_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/invoke"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/thread"
)

const header = "id  file:lines  side  state  messages\n"

func TestThreadsRenderLikeDevelop(t *testing.T) {
	long := strings.Repeat("x", 250)
	tests := []struct {
		name   string
		thread thread.Thread
		want   string
	}{
		{
			"user message",
			thread.Thread{ID: "t1", FilePath: "a.go", StartLine: 3, EndLine: 4, Side: thread.SideLeft, Messages: []thread.Message{{Body: "fix"}}},
			header + "t1  a.go:3-4  left  unresolved  1\n    user: fix\n",
		},
		{
			"resolved agent reply",
			thread.Thread{ID: "t2", FilePath: "b.go", StartLine: 1, EndLine: 1, Side: thread.SideRight, IsResolved: true, Messages: []thread.Message{{Author: "claude", IsAgent: true, Body: "done"}}},
			header + "t2  b.go:1-1  right  resolved  1\n    claude (agent): done\n",
		},
		{
			"general comment",
			thread.Thread{ID: "t3", Messages: []thread.Message{{Author: "ada", Body: "overall"}}},
			header + "t3  general comment  -  unresolved  1\n    ada: overall\n",
		},
		{
			"multi-line body is indented",
			thread.Thread{ID: "t4", FilePath: "a.go", StartLine: 1, EndLine: 1, Side: thread.SideRight, Messages: []thread.Message{{Body: "one\r\ntwo\rthree"}}},
			header + "t4  a.go:1-1  right  unresolved  1\n    user: one\n      two\n      three\n",
		},
		{
			"long body is shortened",
			thread.Thread{ID: "t5", FilePath: "a.go", StartLine: 1, EndLine: 1, Side: thread.SideRight, Messages: []thread.Message{{Body: long}}},
			header + "t5  a.go:1-1  right  unresolved  1\n    user: " + strings.Repeat("x", 200) + "… [shortened; 50 characters not shown]\n",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			built := newRig()
			built.threads.threads = []thread.Thread{tc.thread}
			got := built.text(t, invoke.NameList, `{"includeResolved":true}`)
			equal(t, "Showing all 1 threads.\n"+tc.want, got)
		})
	}
}

func TestListCapsMiddleRepliesButFullViewShowsAll(t *testing.T) {
	messages := make([]thread.Message, 0, 6)
	for _, body := range []string{"m0", "m1", "m2", "m3", "m4", "m5"} {
		messages = append(messages, thread.Message{Body: body})
	}
	built := newRig()
	built.threads.threads = []thread.Thread{{ID: "t1", FilePath: "a.go", StartLine: 1, EndLine: 1, Side: thread.SideRight, Messages: messages}}
	listing := built.text(t, invoke.NameList, `{}`)
	equal(t, "Showing all 1 threads.\n"+header+
		"t1  a.go:1-1  right  unresolved  6\n"+
		"    ... 2 middle replies not shown (root + 3 most recent below); call list_review_threads with threadId=t1 for every message\n"+
		"    user: m0\n    user: m3\n    user: m4\n    user: m5\n", listing)
	full := built.text(t, invoke.NameList, `{"threadId":"t1"}`)
	equal(t, "Showing thread t1 in full: 6 messages.\n"+header+
		"t1  a.go:1-1  right  unresolved  6\n"+
		"    user: m0\n    user: m1\n    user: m2\n    user: m3\n    user: m4\n    user: m5\n", full)
}

func equal(
	t *testing.T,
	want any,
	got any,
) {
	t.Helper()
	if !reflect.DeepEqual(want, got) {
		t.Fatalf("want %#v, got %#v", want, got)
	}
}
