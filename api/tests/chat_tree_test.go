//go:build integration

package tests

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

type agentChatFolderDTO struct {
	ID          string `json:"id"`
	WorkspaceID string `json:"workspaceId"`
	ParentID    string `json:"parentId"`
	Title       string `json:"title"`
	Order       int    `json:"order"`
}

type chatFolderMutation struct {
	Folder  agentChatFolderDTO   `json:"folder"`
	Shifted []agentChatFolderDTO `json:"shifted"`
}

type placedChatDTO struct {
	Chat struct {
		ID       string `json:"id"`
		ParentID string `json:"parentId"`
		Order    int    `json:"order"`
	} `json:"chat"`
	Shifted []agentChatFolderDTO `json:"shifted"`
}

func createChatFolder(
	t *testing.T,
	h *harness,
	base string,
	name string,
	parentID string,
) agentChatFolderDTO {
	t.Helper()
	var out chatFolderMutation
	h.post(base+"/chats/folders",
		map[string]string{"name": name, "parentId": parentID},
		http.StatusCreated, &out)
	require.NotEmpty(t, out.Folder.ID, "a folder create must answer with the row it made")
	return out.Folder
}

func listChatFolders(
	t *testing.T,
	h *harness,
	base string,
) []agentChatFolderDTO {
	t.Helper()
	var folders []agentChatFolderDTO
	h.get(base+"/chats/folders", &folders)
	return folders
}

func placeChat(
	t *testing.T,
	h *harness,
	base string,
	chatID string,
	body map[string]any,
) placedChatDTO {
	t.Helper()
	var out placedChatDTO
	h.patch(base+"/chats/"+chatID+"/placement", body, &out)
	return out
}

func chatFolderByID(
	rows []agentChatFolderDTO,
	id string,
) (agentChatFolderDTO, bool) {
	for _, row := range rows {
		if row.ID == id {
			return row, true
		}
	}
	return agentChatFolderDTO{}, false
}

func chatIDs(
	t *testing.T,
	h *harness,
	base string,
) []string {
	t.Helper()
	h.Quiesce()
	var list []agentChatDTO
	h.get(base+"/chats", &list)
	list = conversationsOnly(list)
	out := make([]string, 0, len(list))
	for _, c := range list {
		out = append(out, c.ID)
	}
	return out
}

const threadStubProviderDescriptorYAML = `id: threadstub
events:
  session_start:
    in: session_start
    map:
      session_id: session_id
  user_prompt:
    in: user_prompt
    map:
      message: prompt
  turn_stop:
    in: turn_stop
    map:
      session_id: session_id
      message: last_assistant_message
runtime:
  transport: hooks
  hooks:
    format: json
mcp_injection:
  - write_file: { path: "{tmp}/runner-token", content: "{runner_token}" }
context_inject:
  - write_file: { path: "{tmp}/context.txt", content: "{context}" }
resume_context_inject:
  - write_file: { path: "{tmp}/context.txt", content: "{context}" }
`

func writeThreadStubProviderDescriptor(
	t *testing.T,
	h *harness,
) {
	t.Helper()
	writeProviderDescriptor(t, h, "threadstub", threadStubProviderDescriptorYAML)
}

func newThreadChat(
	t *testing.T,
	h *harness,
	imported importedRepo,
) (chatID, runnerID string) {
	t.Helper()
	return createStubChat(t, h, imported, "threadstub")
}

func runnerFile(
	t *testing.T,
	h *harness,
	imported importedRepo,
	runnerID string,
	name string,
) string {
	t.Helper()
	chatsDir, err := h.app.Usecases.AgentWorkspaceReader.AgentChatsDir(
		context.Background(), imported.workspaceID,
	)
	require.NoError(t, err)
	data, err := os.ReadFile(filepath.Join(chatsDir, "runners", runnerID+"-threadstub", name))
	require.NoError(t, err, "runner %s wrote no %s", runnerID, name)
	return string(data)
}
