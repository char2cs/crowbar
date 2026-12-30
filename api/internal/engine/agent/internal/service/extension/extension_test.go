package extension_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/agent/background"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/extension"
)

type posts struct {
	texts   []string
	senders []background.Author
	err     error
}

func (p *posts) Send(
	ctx context.Context,
	_ string,
	text string,
	_ string,
	_ string,
	_ *selection.Chat,
) (
	submission.Submission,
	error,
) {
	p.texts = append(p.texts, text)
	p.senders = append(p.senders, submission.SenderOf(ctx))
	return submission.Submission{}, p.err
}

type absent struct{}

func (absent) Get(
	context.Context,
	string,
) (
	record.Record,
	error,
) {
	return record.Record{}, errors.New("no such thread")
}

func (absent) IsWorking(
	domainthread.ID,
) bool {
	return false
}

func (absent) State(
	context.Context,
	string,
) (
	string,
	error,
) {
	return "", errors.New("no such thread")
}

func TestNew_GetRefusesAThreadThatIsGone(t *testing.T) {
	built := extension.New(extension.Deps{Reader: absent{}})

	_, err := built.Get(t.Context(), domainthread.ID("nope"))

	require.ErrorContains(t, err, "nope")
}

func TestNew_PostSendsThePromptToTheThread(t *testing.T) {
	sent := &posts{}

	require.NoError(t, extension.New(extension.Deps{Runs: sent}).Post(t.Context(), "t1", "hello"))

	assert.Equal(t, []string{"hello"}, sent.texts)
}
