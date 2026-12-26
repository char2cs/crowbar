import type { ComponentProps } from 'react'
import { act, fireEvent, render, screen } from '@testing-library/react'
import { vi } from 'vitest'
import type { Value } from 'platejs'
import { PlateController, useEditorRef, type PlateEditor } from 'platejs/react'
import * as commands from '@/features/agent/api/chat/agent-chat-commands'
import * as serialization from '@/features/agent/composer/plate/shape/chat-composer-serialization'
import { AgentChatView } from '@/features/agent/chat/view/agent-chat-view'
import { WorkspaceStoreContext } from '@/features/workspace/stores/registry/workspace-context'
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

export const COMPOSER = /message the agent/i
export const box = (name = COMPOSER) => screen.getByRole('textbox', { name })
export async function focusBox(name = COMPOSER) {
  const el = box(name)
  Object.defineProperty(el, 'isContentEditable', { value: true, configurable: true })
  await act(async () => el.focus())
  return el
}
export async function type(text: string, name = COMPOSER) {
  await focusBox(name)
  await act(async () => grabbed.editor!.tf.insertText(text))
}
export async function press(
  key: string,
  name = COMPOSER,
  modifiers: { metaKey?: boolean; ctrlKey?: boolean } = {},
) {
  fireEvent.keyDown(await focusBox(name), { key, ...modifiers })
}
export const markdown = () => serialization.chatValueToMarkdown(grabbed.editor!.children as Value)

export const submitted = () =>
  vi
    .spyOn(commands, 'submitAgentPrompt')
    .mockResolvedValue({ runnerId: 'r1', terminalSessionId: 'pty1' })

export const plainSend = (text: string) => ({
  wsId: 'w1',
  id: 'c1',
  text,
  clientRequestId: expect.any(String),
  provider: '',
  model: '',
  effort: '',
  retryOf: undefined,
})
