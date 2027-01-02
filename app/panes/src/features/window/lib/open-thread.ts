import { resolveChatProjectId } from '@/features/panes/lib/chat/chat-project'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { postShellFrame } from '@/sdk/shell/post-shell-frame'

export function openThread(threadId: string, wsId: string | null): void {
  if (postShellFrame({ kind: 'pane.open', typeId: 'core.chat', params: { threadId } })) return
  windowPaneStore.getState().paneActions.openChat(threadId, {
    projectId: resolveChatProjectId(threadId, wsId) ?? undefined,
    workspaceId: wsId ?? undefined,
  })
}
