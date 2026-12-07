package variant_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

type captureCase struct {
	name        string
	document    string
	pointers    map[string]string
	want        map[string]any
	wantErr     error
	wantFailure bool
}

func checkCapture(
	t *testing.T,
	tc captureCase,
) {
	t.Helper()
	scope := variant.NewScope("")
	err := variant.CaptureInto(scope, tc.pointers, []byte(tc.document))
	if tc.wantFailure {
		require.Error(t, err)
		return
	}
	require.ErrorIs(t, err, tc.wantErr)
	for name, want := range tc.want {
		got, lookupErr := scope.Expand("${" + name + "}")
		require.NoError(t, lookupErr)
		require.Equal(t, want, fmt.Sprint(got))
	}
}

func TestCapture(t *testing.T) {
	const document = `{"id":"p1","n":12,"items":[{"ref":"a"},{"ref":"b"}],"a/b":"slash","c~d":"tilde"}`
	tests := []captureCase{
		{name: "nothing declared", document: "not json"},
		{name: "a field", document: document, pointers: map[string]string{"id": "/id"}, want: map[string]any{"id": "p1"}},
		{name: "an array element", document: document, pointers: map[string]string{"second": "/items/1/ref"}, want: map[string]any{"second": "b"}},
		{name: "escaped tokens", document: document, pointers: map[string]string{"s": "/a~1b", "t": "/c~0d"}, want: map[string]any{"s": "slash", "t": "tilde"}},
		{name: "a number keeps its text", document: document, pointers: map[string]string{"n": "/n"}, want: map[string]any{"n": "12"}},
		{name: "a missing key", document: document, pointers: map[string]string{"x": "/nope"}, wantErr: variant.ErrNoPointerTarget},
		{name: "an array index out of range", document: document, pointers: map[string]string{"x": "/items/2"}, wantErr: variant.ErrNoPointerTarget},
		{name: "an index that is no number", document: document, pointers: map[string]string{"x": "/items/first"}, wantErr: variant.ErrNoPointerTarget},
		{name: "a step into a scalar", document: document, pointers: map[string]string{"x": "/id/deeper"}, wantErr: variant.ErrNoPointerTarget},
		{name: "a document that is not json", document: "oops", pointers: map[string]string{"x": "/id"}, wantFailure: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			checkCapture(t, tc)
		})
	}
}
