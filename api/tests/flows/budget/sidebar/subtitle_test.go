package sidebar

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
)

func TestFileSubtitlesTimesTheSecondWriteOfEveryWorktree(t *testing.T) {
	trees, folders := []worktree{}, []string{}
	for index := range writes {
		folder := fmt.Sprintf("f%d", index)
		trees, folders = append(trees, checkout(t, folder)), append(folders, folder)
	}
	open := &fakeSession{answer: func(binding.Request) string {
		both := subtitles(oneLine, folders...)
		return both[:len(both)-2] + "," + subtitles(twoLines, folders...)[len(`{"entries":[`):]
	}}
	verdict, err := fileSubtitles(context.Background(), sidebar{open: open, where: sessionTarget(), trees: trees})
	require.NoError(t, err)
	require.Equal(t, writes, verdict.Count)
}

func TestWriteSubtitleNeedsTheNewSubtitle(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	open := &fakeSession{answer: gitAnswer(`{}`, subtitles(oneLine, "a"))}
	_, err := writeSubtitle(ctx, sidebar{open: open, where: sessionTarget()}, checkout(t, "a"), twoLines)
	require.ErrorIs(t, err, context.Canceled)
}
