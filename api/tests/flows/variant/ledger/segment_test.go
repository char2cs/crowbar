package ledger_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/variant/ledger"
)

func TestSegmentPredicates(t *testing.T) {
	const document = `{"id":"p1","rows":[{"kind":"say","seq":1},{"kind":"ask","seq":2},{"kind":"ask","seq":3}],"odd[x":1}`
	tests := []captureCase{
		{name: "a predicate selects the first element whose field equals", document: document, pointers: map[string]string{"seq": "/rows[kind=ask]/seq"}, want: map[string]any{"seq": "2"}},
		{name: "a predicate on a number field", document: document, pointers: map[string]string{"kind": "/rows[seq=3]/kind"}, want: map[string]any{"kind": "ask"}},
		{name: "a predicate on a nested field", document: `{"rows":[{"seq":1,"body":{"server":"a"}},{"seq":2,"body":{"server":"echo"}}]}`, pointers: map[string]string{"seq": "/rows[body.server=echo]/seq"}, want: map[string]any{"seq": "2"}},
		{name: "a predicate with nothing equal", document: document, pointers: map[string]string{"x": "/rows[kind=none]/seq"}, wantErr: ledger.ErrNoPointerTarget},
		{name: "a predicate on a non-array", document: document, pointers: map[string]string{"x": "/id[kind=ask]"}, wantErr: ledger.ErrNoPointerTarget},
		{name: "a predicate on a missing key", document: document, pointers: map[string]string{"x": "/nope[kind=ask]"}, wantErr: ledger.ErrNoPointerTarget},
		{name: "an absent field equals <nil>", document: `{"rows":[{"id":"a","parentId":"p"},{"id":"b"}]}`, pointers: map[string]string{"x": "/rows[parentId=<nil>]/id"}, want: map[string]any{"x": "b"}},
		{name: "an absent nested path never equals <nil>", document: `{"rows":[{"id":"a","body":{}},{"id":"b"}]}`, pointers: map[string]string{"x": "/rows[body.server.name=<nil>]/id"}, wantErr: ledger.ErrNoPointerTarget},
		{name: "a malformed predicate is a plain key", document: document, pointers: map[string]string{"x": "/odd[x"}, want: map[string]any{"x": "1"}},
		{name: "the root document", document: `"v"`, pointers: map[string]string{"x": "/"}, want: map[string]any{"x": "v"}},
		{name: "a top-level array with a predicate", document: `[{"id":"a","k":1},{"id":"b","k":2}]`, pointers: map[string]string{"x": "/[k=2]/id"}, want: map[string]any{"x": "b"}},
		{name: "a negative index counts from the end", document: document, pointers: map[string]string{"seq": "/rows/-1/seq"}, want: map[string]any{"seq": "3"}},
		{name: "a negative index past the start", document: document, pointers: map[string]string{"x": "/rows/-4/seq"}, wantErr: ledger.ErrNoPointerTarget},
		{name: "a top-level array index", document: `[{"id":"a"},{"id":"b"}]`, pointers: map[string]string{"x": "/1/id"}, want: map[string]any{"x": "b"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			checkCapture(t, tc)
		})
	}
}

func TestSegmentDecodesAJSONStringValue(t *testing.T) {
	const document = `{"value":"[{\"message\":\"add logged\"},{\"message\":\"init\"}]","plain":"text","n":3}`
	tests := []captureCase{
		{name: "a field of the decoded document", document: document, pointers: map[string]string{"message": "/value/@json/0/message"}, want: map[string]any{"message": "add logged"}},
		{name: "text that is not JSON", document: document, pointers: map[string]string{"x": "/plain/@json"}, wantErr: ledger.ErrNoPointerTarget},
		{name: "a value that is not text", document: document, pointers: map[string]string{"x": "/n/@json"}, wantErr: ledger.ErrNoPointerTarget},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			checkCapture(t, tc)
		})
	}
}
