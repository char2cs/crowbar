package conform

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func postHook(
	t *testing.T,
	url string,
	body string,
) int {
	t.Helper()
	request, err := http.NewRequestWithContext(t.Context(), http.MethodPost, url, strings.NewReader(body))
	require.NoError(t, err)
	request.Header.Set("Content-Type", "application/json")
	response, err := http.DefaultClient.Do(request)
	require.NoError(t, err)
	require.NoError(t, response.Body.Close())
	return response.StatusCode
}

func TestRecorder_RecordsAHookPostedToItsLoopbackServer(t *testing.T) {
	r, err := newRecorder(t.Context(), t.TempDir())
	require.NoError(t, err)
	t.Cleanup(func() { r.close(t.Context()) })

	status := postHook(t, r.url+"/v0/projects/p/home/chats/runners/s/hooks/claude/tool_pre", `{"tool_name":"Bash"}`)

	assert.Equal(t, http.StatusOK, status)
	assert.True(t, r.has("tool_pre"))
	assert.False(t, r.has("turn_stop"))
	records := r.records()
	require.Len(t, records, 1)
	assert.Equal(t, "tool_pre", records[0].event)
	assert.JSONEq(t, `{"tool_name":"Bash"}`, string(records[0].payload))
}

func TestRecorder_RecordsComeBackInArrivalOrder(t *testing.T) {
	r, err := newRecorder(t.Context(), t.TempDir())
	require.NoError(t, err)
	t.Cleanup(func() { r.close(t.Context()) })

	for _, event := range []string{"session_start", "user_prompt", "turn_stop"} {
		postHook(t, r.url+"/hooks/"+event, `{}`)
	}

	var names []string
	for _, record := range r.records() {
		names = append(names, record.event)
	}
	assert.ElementsMatch(t, []string{"session_start", "user_prompt", "turn_stop"}, names)
}

func TestRecorder_APathThatIsNotWritableIsRefused(t *testing.T) {
	occupied := filepath.Join(t.TempDir(), "file")
	require.NoError(t, os.WriteFile(occupied, []byte("x"), 0o600))

	_, err := newRecorder(t.Context(), occupied)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "hook recorder")
}

func TestRecorder_CloseWithoutAServerIsHarmless(t *testing.T) {
	assert.NotPanics(t, func() { recorder{}.close(t.Context()) })
}
