package chatdir_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/access/chatdir"
)

var errBoom = errors.New("boom")

type chats struct {
	own map[string]string
	err error
}

func (c chats) Directory(
	_ context.Context,
	threadID string,
) (
	string,
	error,
) {
	return c.own[threadID], c.err
}

func TestDirectory_AFailureToReadItIsReportedWithTheChat(t *testing.T) {
	places := chatdir.NewDocuments(placedDocuments{}, chats{err: errBoom})

	_, err := places.Place(t.Context(), "t1")

	require.ErrorIs(t, err, errBoom)
	require.ErrorContains(t, err, "t1")
}
