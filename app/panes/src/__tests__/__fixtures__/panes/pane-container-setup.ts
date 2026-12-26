import { createElement, Fragment, useEffect } from 'react'
import { useStore } from 'zustand'
import { act, render } from '@testing-library/react'
import { vi } from 'vitest'
import { WorkspaceStoreContext } from '@/features/workspace/stores/registry/workspace-context'
import type { createWorkspaceStore } from '@/features/workspace/stores/workspace-store'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { ROOT_PANE_ID } from '@/features/panes/lib/pane-constants'
import type { PanePosition } from '@/features/panes/types/pane/pane-position'
import type { PaneGroup } from '@/features/panes/types/pane/pane-group'
import type { PaneContent } from '@/features/panes/types/content/pane-content'

import * as sidebar from '@/components/ui/sidebar/sidebar-context'
import * as terminalPane from '@/features/panes/components/content/terminal-pane'
import * as chatPaneGate from '@/features/agent/pane/agent-chat-pane-gate'
import * as editorPane from '@/features/panes/components/editor/editor-pane'
import * as newTabView from '@/features/panes/components/content/new-tab-view'
import * as tabBar from '@/features/tabs/components/bar/tab-bar'
import * as splitDropOverlay from '@/features/panes/components/split/split-drop-overlay'
import { PaneContainer } from '@/features/panes/components/pane-container'
import { EditorHostRegistry } from '@/features/panes/components/editor/editor-host-registry'

export const sidebarOpenOverride = { current: true }
vi.spyOn(sidebar, 'useSidebarOptional').mockImplementation(
  () => ({ open: sidebarOpenOverride.current }) as ReturnType<typeof sidebar.useSidebarOptional>,
)

export const terminalMountCount = { current: 0 }
vi.spyOn(terminalPane, 'TerminalPane').mockImplementation(
  ({ sessionId, bufferId, isActive, isVisible }) => {
    useEffect(() => {
      terminalMountCount.current += 1
    }, [])
    return createElement('div', {
      'data-testid': `terminal-marker-${bufferId}`,
      'data-session-id': sessionId ?? '',
      'data-active': String(isActive ?? ''),
      'data-visible': String(isVisible ?? ''),
    })
  },
)

vi.spyOn(chatPaneGate, 'AgentChatPaneGate').mockImplementation(
  ({ chatId, runnerId, wsId, isActivePane, isVisible }) =>
    createElement('div', {
      'data-testid': `chat-${chatId}`,
      'data-runner-id': runnerId,
      'data-ws-id': wsId,
      'data-active-pane': String(isActivePane),
      'data-visible': String(isVisible),
    }),
)

export const editorMountCount = { current: 0 }
vi.spyOn(editorPane, 'EditorPane').mockImplementation(({ bufferId, isActiveSurface }) => {
  useEffect(() => {
    editorMountCount.current += 1
  }, [])
  return createElement('div', {
    'data-testid': `editor-marker-${bufferId}`,
    'data-active-surface': String(isActiveSurface),
  })
})

vi.spyOn(newTabView, 'NewTabView').mockImplementation(({ paneId, wsId }) =>
  createElement('div', {
    'data-testid': 'new-tab-marker',
    'data-pane-id': paneId ?? '',
    'data-ws-id': wsId ?? '',
  }),
)

vi.spyOn(tabBar, 'default').mockImplementation(() =>
  createElement('div', { 'data-testid': 'tab-bar-marker' }),
)

export const centerDropPayload = {
  current: { bufferId: 'existing-tab', paneId: 'phantom-source-pane' },
}
const TAB_DATA_TYPE = 'application/tab-data'
const rightDropPayload = { bufferId: 'existing-tab', paneId: 'phantom-source-pane' }

function dropEvent(payload: () => unknown) {
  const dataTransfer = {
    getData: (type: string) => (type === TAB_DATA_TYPE ? JSON.stringify(payload()) : ''),
  }
  return { dataTransfer } as never
}

vi.spyOn(splitDropOverlay, 'SplitDropOverlay').mockImplementation(({ onDrop }) =>
  createElement(
    Fragment,
    null,
    createElement('button', {
      type: 'button',
      'data-testid': 'split-drop-trigger-right',
      onClick: () =>
        onDrop(
          'right',
          dropEvent(() => rightDropPayload),
        ),
    }),
    createElement('button', {
      type: 'button',
      'data-testid': 'split-drop-trigger-center',
      onClick: () =>
        onDrop(
          'center',
          dropEvent(() => centerDropPayload.current),
        ),
    }),
  ),
)

function PaneHost({ position, showing }: { position?: PanePosition; showing?: boolean }) {
  const pane = useStore(windowPaneStore, (s) => s.panes[ROOT_PANE_ID])
  if (!pane) return null
  return createElement(PaneContainer, { pane, position, showing })
}

interface RenderPaneOptions {
  position?: PanePosition
  showing?: boolean
}

export async function renderPane(
  store: ReturnType<typeof createWorkspaceStore>,
  { position, showing }: RenderPaneOptions = {},
) {
  await act(async () => {
    render(
      createElement(
        WorkspaceStoreContext.Provider,
        { value: store },
        createElement(Fragment, null, [
          createElement(PaneHost, { position, showing, key: 'pane' }),
          createElement(EditorHostRegistry, { key: 'editor-host' }),
        ]),
      ),
    )
  })
}

export function pushBuffer(buffer: PaneContent): void {
  windowPaneStore.setState((state) => {
    state.buffers.push(buffer)
    return state
  })
}

function patchRootPane(patch: Partial<PaneGroup>): void {
  windowPaneStore.setState((state) => {
    const pane = state.panes[ROOT_PANE_ID]
    if (pane) Object.assign(pane, patch)
    return state
  })
}

export const showEditorView = () => patchRootPane({ editorOpen: true })
export const hideEditorView = () => patchRootPane({ editorOpen: false })
export const showChatTabOnly = () => patchRootPane({ editorOpen: false, chatSelected: true })

export function seedEditorTab(
  _store: ReturnType<typeof createWorkspaceStore>,
  paneId: string,
  id: string,
  overrides: { isPreview?: boolean } = {},
) {
  pushBuffer({
    id,
    type: 'editor',
    authority: 'workspace',
    path: `/${id}.ts`,
    name: `${id}.ts`,
    isDirty: false,
    isVirtual: false,
    isPreview: overrides.isPreview ?? false,
    workspaceId: 'w1',
  })
  windowPaneStore.getState().paneActions.addEditorTabToPane(paneId, {
    id,
    type: 'editor',
    name: `${id}.ts`,
    workspaceId: 'w1',
  })
}

export function seedTerminalTab(
  _store: ReturnType<typeof createWorkspaceStore>,
  paneId: string,
  id: string,
) {
  pushBuffer({
    id,
    type: 'terminal',
    name: `term-${id}`,
    sessionId: `session-${id}`,
    isPinned: false,
    workspaceId: 'w1',
  })
  windowPaneStore.getState().paneActions.addEditorTabToPane(paneId, {
    id,
    type: 'terminal',
    name: `term-${id}`,
    workspaceId: 'w1',
  })
}

export function seedNewTabPage(paneId: string, id: string) {
  pushBuffer({ id, type: 'newTabPage', name: 'New Tab', isPinned: false, workspaceId: 'w1' })
  windowPaneStore.getState().paneActions.addEditorTabToPane(paneId, {
    id,
    type: 'newTabPage',
    name: 'New Tab',
    workspaceId: 'w1',
  })
}
