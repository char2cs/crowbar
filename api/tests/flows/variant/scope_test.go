package variant_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

type expandCase struct {
	name    string
	value   any
	want    any
	wantErr error
}

func checkExpand(
	t *testing.T,
	scope *variant.Scope,
	tc expandCase,
) {
	t.Helper()
	got, err := scope.Expand(tc.value)
	require.ErrorIs(t, err, tc.wantErr)
	if tc.wantErr == nil {
		require.Equal(t, tc.want, got)
	}
}

func TestScope_Expand(t *testing.T) {
	scope := variant.NewScope("/data")
	scope.Set("id", "abc")
	scope.Set("count", 7)
	tests := []expandCase{
		{name: "plain text", value: "hello", want: "hello"},
		{name: "a lone reference keeps its type", value: "${count}", want: 7},
		{name: "a reference inside text", value: "thread-${id}-${count}", want: "thread-abc-7"},
		{name: "a fixture path", value: "${fixture.a/b.txt}", want: "/data/a/b.txt"},
		{name: "nested maps and lists", value: map[string]any{"ids": []any{"${id}", 1}, "n": map[string]any{"k": "${count}"}}, want: map[string]any{"ids": []any{"abc", 1}, "n": map[string]any{"k": 7}}},
		{name: "a number passes through", value: 3, want: 3},
		{name: "an unknown name", value: "${missing}", wantErr: variant.ErrUnresolved},
		{name: "an unknown name inside text", value: "x-${missing}", wantErr: variant.ErrUnresolved},
		{name: "an unknown name in a list", value: []any{"${missing}"}, wantErr: variant.ErrUnresolved},
		{name: "an unknown name in a map", value: map[string]any{"k": "${missing}"}, wantErr: variant.ErrUnresolved},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			checkExpand(t, scope, tc)
		})
	}
}

func TestScope_ExpandHelpers(t *testing.T) {
	scope := variant.NewScope("/data")
	scope.Set("id", "abc")

	nothing, err := scope.ExpandMap(nil)
	require.NoError(t, err)
	require.Nil(t, nothing)

	text, err := scope.ExpandText("${id}")
	require.NoError(t, err)
	require.Equal(t, "abc", text)

	texts, err := scope.ExpandTexts([]string{"a", "${id}"})
	require.NoError(t, err)
	require.Equal(t, []string{"a", "abc"}, texts)

	_, err = scope.ExpandTexts([]string{"${nope}"})
	require.ErrorIs(t, err, variant.ErrUnresolved)
	_, err = scope.ExpandText("${nope}")
	require.ErrorIs(t, err, variant.ErrUnresolved)
}

type readFixtureCase struct {
	name     string
	relative string
	want     string
	wantErr  bool
}

func checkReadFixture(
	t *testing.T,
	dir string,
	tc readFixtureCase,
) {
	t.Helper()
	got, err := variant.NewScope(dir).ReadFixture(tc.relative)
	if tc.wantErr {
		require.Error(t, err)
		return
	}
	require.NoError(t, err)
	require.Equal(t, tc.want, got)
}

func TestScope_ReadFixture(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "mcp"), 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "mcp", "in.jsonl"), []byte("line\n"), 0o600))
	tests := []readFixtureCase{
		{name: "a file", relative: "mcp/in.jsonl", want: "line\n"},
		{name: "a missing file", relative: "mcp/absent", wantErr: true},
		{name: "a path that escapes", relative: "../x", wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			checkReadFixture(t, dir, tc)
		})
	}
	_, err := variant.NewScope(filepath.Join(dir, "absent")).ReadFixture("x")
	require.Error(t, err)
}
