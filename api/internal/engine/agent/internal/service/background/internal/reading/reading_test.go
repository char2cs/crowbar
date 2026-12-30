package reading_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/agent"
	"github.com/char2cs/crowbar/api/internal/domain/agent/background"
	"github.com/char2cs/crowbar/api/internal/domain/chat"
	domainledger "github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/background/internal/reading"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/quiet"
)

type world struct {
	record record.Record
	turns  []chat.LedgerTurn
	err    error
}

func (w world) Get(
	context.Context,
	string,
) (
	record.Record,
	error,
) {
	return w.record, w.err
}

func (w world) State(
	context.Context,
	string,
) (
	ledger.State,
	error,
) {
	return domainledger.Fold("t1", nil), nil
}

func (w world) Turns(
	context.Context,
	string,
) (
	[]chat.LedgerTurn,
	error,
) {
	return w.turns, nil
}

func (w world) List(
	context.Context,
) (
	[]agent.Provider,
	error,
) {
	return []agent.Provider{{ID: "levelled", PermissionLevels: []string{"trusted"}}, {ID: "unlevelled"}}, nil
}

func (w world) Of(
	context.Context,
	string,
) (
	quiet.Verdict,
	error,
) {
	return quiet.Verdict{State: background.StateQuiet, End: background.EndDone}, nil
}

func chats(
	w world,
) reading.Reading {
	return reading.New(reading.Deps{Records: w, Ledger: w, Turns: w, Providers: w, Judge: w})
}

func said() []chat.LedgerTurn {
	at := time.Unix(1, 0)
	return []chat.LedgerTurn{
		{Author: background.AuthorExtension, Text: "look", At: at},
		{Role: chat.TurnRoleNotice, Text: "a notice", At: at},
		{Author: background.AuthorAgent, Text: "looked", At: at},
		{Author: background.AuthorPerson, Text: "thanks", At: at},
	}
}

func TestReadingStatus_SaysHowTheChatStands(t *testing.T) {
	tests := []struct {
		name     string
		provider string
		turns    []chat.LedgerTurn
		level    string
		person   bool
	}{
		{name: "a person wrote in it", provider: "levelled", turns: said(), level: "trusted", person: true},
		{name: "nobody did", provider: "levelled", turns: said()[:3], level: "trusted"},
		{name: "a provider without levels has none", provider: "unlevelled"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			found := record.Record{ProviderID: tc.provider, Title: "A title", Cwd: "/w", PermissionLevel: "trusted"}

			got, err := chats(world{record: found, turns: tc.turns}).Status(t.Context(), "t1")

			require.NoError(t, err)
			assert.Equal(t, background.ChatStatus{
				Thread: "t1", Title: "A title", State: background.StateQuiet, End: background.EndDone,
				Level: tc.level, Cwd: "/w", PersonWrote: tc.person,
			}, got)
		})
	}
}

func TestReadingMessages_GivesTheLastOnesSomebodyWrote(t *testing.T) {
	tests := []struct {
		name string
		last int
		want []string
	}{
		{name: "the last two", last: 2, want: []string{"looked", "thanks"}},
		{name: "more than there are", last: 50, want: []string{"look", "looked", "thanks"}},
		{name: "none asked for", want: []string{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := chats(world{turns: said()}).Messages(t.Context(), "t1", tc.last)

			require.NoError(t, err)
			assert.Equal(t, tc.want, texts(got))
		})
	}
}

func texts(
	messages []background.Message,
) (out []string) {
	out = make([]string, len(messages))
	for i, message := range messages {
		out[i] = message.Text
	}
	return out
}

func TestReadingProviders_ListsWhatCanStartAChat(t *testing.T) {
	got, err := chats(world{}).Providers(t.Context())

	require.NoError(t, err)
	assert.Len(t, got, 2)
}

func TestReadingStatus_ReportsAChatItCannotRead(t *testing.T) {
	boom := errors.New("boom")

	_, err := chats(world{err: boom}).Status(t.Context(), "t1")

	require.ErrorIs(t, err, boom)
}

func TestReadingDirectory_IsOnlyAChatsOwnWhenAnExtensionStartedIt(t *testing.T) {
	boom := errors.New("boom")
	tests := []struct {
		name  string
		world world
		want  string
		err   error
	}{
		{name: "a chat in the background", world: world{record: record.Record{CreatedBy: "tracker", Background: true, Cwd: "/checkout"}}, want: "/checkout"},
		{name: "a thread an extension started for somebody", world: world{record: record.Record{CreatedBy: "tracker", Cwd: "/w"}}},
		{name: "a person's chat", world: world{record: record.Record{Cwd: "/w"}}},
		{name: "a chat that is not there", world: world{err: record.ErrNotFound}},
		{name: "a chat that cannot be read", world: world{err: boom}, err: boom},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := chats(tc.world).Directory(t.Context(), "t1")

			require.ErrorIs(t, err, tc.err)
			assert.Equal(t, tc.want, got)
		})
	}
}
