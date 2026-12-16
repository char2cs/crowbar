//go:build integration

package tests

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

type askState struct {
	ID, Resolution string
	Answerable     bool
	Options        []struct{ ID, Kind string }
}

func asksOf(
	t *testing.T,
	h *harness,
	chatID string,
) (
	asks []askState,
) {
	t.Helper()
	for _, frame := range chatRows(t, h, chatID) {
		switch frame.Row.Kind {
		case ledger.KindAsk:
			asks = appendAsk(t, asks, frame.Row)
		case ledger.KindAskResolved:
			resolveAsk(t, asks, frame.Row)
		}
	}
	return asks
}

func appendAsk(
	t *testing.T,
	asks []askState,
	row ledger.Row,
) []askState {
	t.Helper()
	var body ledger.Ask
	require.NoError(t, json.Unmarshal(row.Body, &body))
	if body.Kind == "" {
		return asks
	}
	ask := askState{ID: body.AskID, Answerable: body.Answerable}
	if len(body.Options) > 0 {
		require.NoError(t, json.Unmarshal(body.Options, &ask.Options))
	}
	return append(asks, ask)
}

func resolveAsk(
	t *testing.T,
	asks []askState,
	row ledger.Row,
) {
	t.Helper()
	var body ledger.AskResolved
	require.NoError(t, json.Unmarshal(row.Body, &body))
	for index := range asks {
		if asks[index].ID == body.AskID {
			asks[index].Resolution = body.Resolution
		}
	}
}

func openAsks(
	asks []askState,
) []askState {
	return slices.DeleteFunc(asks, func(ask askState) bool { return ask.Resolution != "" })
}
