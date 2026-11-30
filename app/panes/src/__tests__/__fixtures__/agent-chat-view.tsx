import type { ComponentProps } from 'react'
import { render } from '@testing-library/react'
import { PlateController, useEditorRef, type PlateEditor } from 'platejs/react'
import { AgentChatView } from '@/features/agent/chat/agent-chat-view'
import { WorkspaceStoreContext } from '@/features/workspace/stores/workspace-context'
import { createWorkspaceStore } from '@/features/workspace/stores/workspace-store'

export const grabbed: { editor?: PlateEditor } = {}
function GrabEditor() {
  grabbed.editor = useEditorRef()
  return null
}

export function drawChatView(
  chatId: string,
  overrides: Partial<ComponentProps<typeof AgentChatView>> = {},
) {
  const props: ComponentProps<typeof AgentChatView> = {
    wsId: 'w1',
    chatId,
    providerId: 'provider-b',
    providers: [],
    live: true,
    canSend: true,
    active: true,
    visible: true,
    isActivePane: true,
    onOpenTerminal: () => {},
    provider: 'provider-b',
    model: '',
    effort: '',
    onSelectionChange: () => {},
    presentation: 'chat',
    splitEnabled: false,
    onSelectPresentation: () => {},
    ...overrides,
  }
  const store = createWorkspaceStore('w1')
  const tree = (next: Partial<ComponentProps<typeof AgentChatView>> = {}) => (
    <PlateController>
      <WorkspaceStoreContext.Provider value={store}>
        <AgentChatView {...props} {...next} />
      </WorkspaceStoreContext.Provider>
      <GrabEditor />
    </PlateController>
  )
  const view = render(tree())
  return { ...view, redraw: (next: Parameters<typeof tree>[0]) => view.rerender(tree(next)) }
}
