//go:build integration

package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
)

func postPrompt(t *testing.T, h *harness, imported importedRepo, chatID, text, requestID string) int {
	t.Helper()
	body, err := json.Marshal(map[string]string{"text": text, "clientRequestId": requestID})
	require.NoError(t, err)
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost,
		h.url+repoBase(imported)+"/chats/"+chatID+"/prompts", bytes.NewReader(body))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	resp, err := h.server.Client().Do(req)
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())
	return resp.StatusCode
}

func untilSettled(t *testing.T, h *harness, chatID, requestID string) ledger.PromptSettled {
	t.Helper()
	var settled []ledger.PromptSettled
	require.Eventually(t, func() bool {
		settled = settledAs(t, chatRows(t, h, chatID), requestID)
		return len(settled) > 0
	}, 10*time.Second, 10*time.Millisecond, "the prompt was never settled")
	return settled[0]
}
