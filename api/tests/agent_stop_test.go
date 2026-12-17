//go:build integration

package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/http/httptrace"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

func TestRegression_APromptSentDuringAStopRunsAsTheNextTurn(t *testing.T) {
	c := newTurnChat(t, newHarness(t))
	c.startTurn(t, c.launch, "A")
	quitting, letGo := make(chan struct{}), make(chan struct{})
	release := sync.OnceFunc(func() { close(letGo) })
	gate := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		close(quitting)
		<-letGo
	}))
	defer gate.Close()
	defer release()
	c.launch.OnQuit(t, c.fake, gate.URL, "claude", "turn_stop", []byte(`{}`))
	chat := c.h.url + repoBase(c.imported) + "/chats/" + c.chatID

	stopped := postAsync(t, chat+"/stop", nil, nil)
	<-quitting
	sent := make(chan struct{})
	prompted := postAsync(t, chat+"/prompts", map[string]string{"text": "next", "clientRequestId": uuid.NewString()}, sent)
	<-sent
	release()

	assert.Equal(t, http.StatusNoContent, <-stopped)
	require.Equal(t, http.StatusOK, <-prompted, "the prompt waits the stop out, then runs")
	c.h.QuiesceReactors()
	next := getAgentChat(t, c.h, repoBase(c.imported), c.chatID).LiveRunnerID
	require.NotEqual(t, c.launch.RunnerID, next, "the prompt launched the chat's next CLI")
	c.fake.AwaitLaunch(t, next)
}

func TestRegression_AnIdleAgentEndsWhenItsLastViewerLeaves(t *testing.T) {
	c := newTurnChat(t, newHarness(t))
	viewer := dialStream(t, c.h)
	viewer.Hold(t, "chat:"+c.chatID)
	c.startTurn(t, c.launch, "A")
	c.hook(t, c.launch, "turn_stop", map[string]any{"prompt_id": "A", "last_assistant_message": "done"})
	c.feed.awaitTurnEnd(c.chatID)
	require.Equal(t, c.launch.RunnerID, getAgentChat(t, c.h, repoBase(c.imported), c.chatID).LiveRunnerID,
		"precondition: a watched agent outlives its turn")

	require.NoError(t, viewer.conn.Close())
	c.feed.awaitRunnerGone(c.chatID, c.launch.RunnerID)
	assert.Equal(t, "unviewed", exitReason(t, c.h, c.imported, c.chatID))

	next := promptLaunch(t, c.h, c.imported, c.fake, c.chatID, "again", "")
	assert.Equal(t, argAfter(c.launch.Argv, "--session-id"), argAfter(next.Argv, "--resume"),
		"reopening the chat resumes the conversation the idle agent left")
}

func TestRegression_AWorkingAgentOutlivesItsLastViewerUntilItsTurnEnds(t *testing.T) {
	c := newTurnChat(t, newHarness(t))
	viewer := dialStream(t, c.h)
	scope := "chat:" + c.chatID
	viewer.Hold(t, scope)
	c.startTurn(t, c.launch, "A")

	viewer.Unsub(t, scope)
	viewer.Hold(t, "projects")
	require.True(t, c.working(t), "the agent keeps working with nobody watching")

	c.hook(t, c.launch, "turn_stop", map[string]any{"prompt_id": "A", "last_assistant_message": "done"})
	c.feed.awaitRunnerGone(c.chatID, c.launch.RunnerID)
	turn, _ := chatState(t, c.h, c.chatID).LastTurn()
	assert.Equal(t, ledger.TurnStatusDone, turn.Status, "the turn ran to completion before the agent was ended")
	assert.Equal(t, "unviewed", exitReason(t, c.h, c.imported, c.chatID))
}

func postAsync(t *testing.T, url string, body any, wrote chan struct{}) <-chan int {
	t.Helper()
	raw, err := json.Marshal(body)
	require.NoError(t, err)
	ctx := t.Context()
	if wrote != nil {
		ctx = httptrace.WithClientTrace(ctx, &httptrace.ClientTrace{
			WroteRequest: func(httptrace.WroteRequestInfo) { close(wrote) },
		})
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(raw))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	status := make(chan int, 1)
	go func() {
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			status <- 0
			return
		}
		if resp.Body.Close() != nil {
			status <- 0
			return
		}
		status <- resp.StatusCode
	}()
	return status
}
