package orphan_test

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/orphan"
)

func TestStore_AddThenRemove(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "records")
	store, err := orphan.NewStore(dir)
	require.NoError(t, err)
	pid := os.Getpid()
	path := filepath.Join(dir, strconv.Itoa(pid)+".json")

	require.NoError(t, store.Add(pid))
	require.FileExists(t, path)

	require.NoError(t, store.Remove(pid))
	require.NoFileExists(t, path)
	require.NoError(t, store.Remove(pid), "removing an absent record is not an error")
}

func TestStore_AddIgnoresAnEndedProcess(t *testing.T) {
	dir := t.TempDir()
	store, err := orphan.NewStore(dir)
	require.NoError(t, err)

	require.NoError(t, store.Add(1<<22))

	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	require.Empty(t, entries)
}

func TestSweepDeletesMalformedRecords(t *testing.T) {
	tests := []struct {
		name    string
		file    string
		content string
	}{
		{name: "not json", file: "7.json", content: "{"},
		{name: "reserved group", file: "1.json", content: `{"group":1,"start":"1","boot":"b"}`},
		{name: "own group", file: "0.json", content: `{"group":0,"start":"1","boot":"b"}`},
		{name: "name differs from group", file: "9.json", content: `{"group":8,"start":"1","boot":"b"}`},
		{name: "missing start", file: "6.json", content: `{"group":6,"boot":"b"}`},
		{name: "foreign file", file: "notes.txt", content: "x"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			require.NoError(t, os.WriteFile(filepath.Join(dir, tt.file), []byte(tt.content), 0o600))
			require.NoError(t, newSweeper(t, dir).Sweep(context.Background()))
			entries, err := os.ReadDir(dir)
			require.NoError(t, err)
			require.Empty(t, entries)
		})
	}
}
