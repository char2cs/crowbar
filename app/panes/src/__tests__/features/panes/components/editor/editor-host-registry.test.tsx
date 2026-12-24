import { createElement, useEffect } from 'react'
import { act, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { WindowPaneState } from '@/features/panes/stores/window-pane-state'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import { ROOT_PANE_ID } from '@/features/panes/lib/pane-constants'
import {
  clearEditorPortalEntry,
  setEditorPortalEntry,
} from '@/features/panes/lib/buffer/editor-portal-registry'

const { editorMountCount } = vi.hoisted(() => ({ editorMountCount: { current: 0 } }))
vi.mock('@/features/panes/components/editor/editor-pane', () => ({
  EditorPane: ({ bufferId }: { bufferId: string }) => {
    useEffect(() => void (editorMountCount.current += 1), [])
    return createElement('div', { 'data-testid': `editor-marker-${bufferId}` })
  },
}))

import { EditorHostRegistry } from '@/features/panes/components/editor/editor-host-registry'

let portalTargets: HTMLElement[] = []
function createPortalTarget(): HTMLDivElement {
  const node = document.createElement('div')
  document.body.appendChild(node)
  portalTargets.push(node)
  return node
}

beforeEach(() => {
  resetWindowPaneStoreForTests()
  editorMountCount.current = 0
  portalTargets = []
})
afterEach(() => {
  for (const node of portalTargets) {
    clearEditorPortalEntry(ROOT_PANE_ID, node as HTMLDivElement)
    node.remove()
  }
})

function editorBuffer(id: string) {
  return {
    id,
    type: 'editor' as const,
    authority: 'workspace' as const,
    path: `/${id}.ts`,
    name: `${id}.ts`,
    isDirty: false,
    isVirtual: false,
    isPinned: false,
    isPreview: false,
    workspaceId: 'w1',
  }
}

const withBuffer = (buffer: ReturnType<typeof editorBuffer>) => (state: WindowPaneState) => {
  state.buffers.push(buffer)
  return state
}

function seedEditorTab(paneId: string, id: string) {
  windowPaneStore.setState(withBuffer(editorBuffer(id)))
  windowPaneStore.getState().paneActions.addEditorTabToPane(paneId, {
    id,
    type: 'editor',
    name: `${id}.ts`,
    workspaceId: 'w1',
  })
}

function publishEntry(node: HTMLDivElement) {
  setEditorPortalEntry(ROOT_PANE_ID, {
    node,
    activeEditorBufferId: 'tab-a',
    isActiveSurface: true,
    showing: true,
  })
}

describe('EditorHostRegistry / EditorHostSlot', () => {
  it('does not unmount the portaled EditorPane across a clear-then-reset of its registry entry', async () => {
    seedEditorTab(ROOT_PANE_ID, 'tab-a')
    const node = createPortalTarget()

    render(createElement(EditorHostRegistry))

    act(() => publishEntry(node))

    const before = await screen.findByTestId('editor-marker-tab-a')
    expect(editorMountCount.current).toBe(1)

    act(() => clearEditorPortalEntry(ROOT_PANE_ID, node))
    act(() => publishEntry(node))

    expect(screen.getByTestId('editor-marker-tab-a')).toBe(before)
    expect(editorMountCount.current).toBe(1)
  })

  it('does unmount once the pane genuinely loses its last editor tab', async () => {
    seedEditorTab(ROOT_PANE_ID, 'tab-a')
    const node = createPortalTarget()

    render(createElement(EditorHostRegistry))
    act(() => publishEntry(node))
    await screen.findByTestId('editor-marker-tab-a')

    act(() => windowPaneStore.getState().paneActions.removeEditorTabFromPane(ROOT_PANE_ID, 'tab-a'))

    expect(screen.queryByTestId('editor-marker-tab-a')).not.toBeInTheDocument()
  })
})
