package lead_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/chat"
	"github.com/char2cs/crowbar/api/internal/domain/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lookup"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/lead"
)

const mention = "see [Ledger](chats/t2)"

var errBroken = errors.New("broken")

type rig struct {
	recordErr error
	readErr   error
	toolsErr  error
	keepErr   error
	toolsOff  bool
	kept      []string
}

func (r *rig) ReadChatLog(
	context.Context,
	string,
) (
	[]chat.Turn,
	error,
) {
	return []chat.Turn{{Speaker: "user", Body: "hello"}}, r.readErr
}

func (r *rig) keep(
	threadID string,
	name string,
	data []byte,
) (
	string,
	error,
) {
	r.kept = append(r.kept, threadID+"/"+name+"\n"+string(data))
	return "/home/" + name, r.keepErr
}

func (r *rig) lead() lead.Lead {
	return lead.New(lead.Deps{
		Record: func(
			_ context.Context,
			id string,
		) (
			record.Record,
			error,
		) {
			return record.Record{ID: id}, r.recordErr
		},
		Logs: r,
		MCPEnabled: func(
			context.Context,
			string,
		) (
			bool,
			error,
		) {
			return !r.toolsOff, r.toolsErr
		},
		Keep: r.keep,
	})
}

func (r *rig) note(
	t *testing.T,
	d *mapping.AliasDescriptor,
	text string,
) (
	string,
	error,
) {
	t.Helper()
	return r.lead().Lead(prompt.WithPerson(t.Context()), about(d, text))
}

func about(
	d *mapping.AliasDescriptor,
	text string,
) submission.Request[*mapping.AliasDescriptor] {
	return submission.Request[*mapping.AliasDescriptor]{
		Record: record.Record{ID: "t1"}, Text: text, Target: submission.Target[*mapping.AliasDescriptor]{Descriptor: d},
	}
}

func shipped(
	t *testing.T,
) *mapping.AliasDescriptor {
	t.Helper()
	d, err := lookup.NewDescriptors(descriptor.New(t.TempDir())).Get(t.Context(), "claude")
	require.NoError(t, err)
	return d
}

func TestLead_SaysNothing(t *testing.T) {
	cases := map[string]string{
		"without a mention":                 "hello",
		"before a command the CLI must see": "/review " + mention,
	}
	for name, text := range cases {
		t.Run(name, func(t *testing.T) {
			note, err := (&rig{}).note(t, shipped(t), text)

			require.NoError(t, err)
			assert.Empty(t, note)
		})
	}
}

func TestLead_SaysNothingForAMessageNoPersonSent(t *testing.T) {
	r := &rig{recordErr: record.ErrNotFound}

	note, err := r.lead().Lead(t.Context(), about(shipped(t), mention))

	require.NoError(t, err)
	assert.Empty(t, note)
}

func TestLead_NamesEachThreadOnce(t *testing.T) {
	note, err := (&rig{}).note(t, shipped(t), mention+" and [Other](chats/t3), then "+mention)

	require.NoError(t, err)
	assert.Equal(t, 2, strings.Count(note, "<system-reminder>"))
	assert.Equal(t, 1, strings.Count(note, `chatId="t2"`))
	assert.Equal(t, 1, strings.Count(note, `chatId="t3"`))
}

func TestLead_HandsTheTurnsToAnAgentThatHasNoTools(t *testing.T) {
	toolless := &mapping.AliasDescriptor{ID: "plain"}
	cases := []struct {
		name string
		rig  *rig
		d    *mapping.AliasDescriptor
		text string
	}{
		{name: "switched off", rig: &rig{toolsOff: true}, d: shipped(t), text: mention},
		{name: "switched off, with a command", rig: &rig{toolsOff: true}, d: shipped(t), text: "/review " + mention},
		{name: "never had any", rig: &rig{}, d: toolless, text: mention},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			note, err := tc.rig.note(t, tc.d, tc.text)

			require.NoError(t, err)
			assert.Contains(t, note, "/home/thread-t2.md")
			want := "t1/thread-t2.md\nThe last 1 of 1 turns of another thread in Crowbar, oldest first.\n\nuser: hello\n\n"
			assert.Equal(t, []string{want}, tc.rig.kept)
		})
	}
}

func TestLead_Refuses(t *testing.T) {
	cases := []struct {
		name string
		rig  *rig
		want error
	}{
		{name: "a thread that is gone", rig: &rig{recordErr: record.ErrNotFound}, want: submission.ErrMentionGone},
		{name: "a thread it cannot look up", rig: &rig{recordErr: errBroken}, want: errBroken},
		{name: "an unknown tool switch", rig: &rig{toolsErr: errBroken}, want: errBroken},
		{name: "a thread it cannot read", rig: &rig{toolsOff: true, readErr: errBroken}, want: errBroken},
		{name: "a file it cannot keep", rig: &rig{toolsOff: true, keepErr: errBroken}, want: errBroken},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			note, err := tc.rig.note(t, shipped(t), mention)

			require.ErrorIs(t, err, tc.want)
			assert.Empty(t, note)
		})
	}
}
