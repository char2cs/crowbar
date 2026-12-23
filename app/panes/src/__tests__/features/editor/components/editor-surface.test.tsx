import { cleanup, render } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { EditorSurface } from '@/features/editor/components/editor-surface'
import type { EditorHost } from '@/features/editor/host/editor-host'
import { useEditorStateStore } from '@/features/editor/stores/state-store'
import { ROOT_PANE_ID } from '@/features/panes/lib/pane-constants'
import {
  activateEditorBuffer,
  resetWindowPaneStoreForTests,
} from '@/__tests__/__fixtures__/panes/window-pane-store'
import type { EditorContent } from '@/features/panes/types/editor/editor-content'

vi.mock('@/features/editor/monaco/theme/define-theme', () => ({
  defineMonacoTheme: (name: string) => name,
}))

class FakeResizeObserver {
  observe() {}
  disconnect() {}
}

const buffer: EditorContent = {
  id: 'b1',
  type: 'editor',
  authority: 'workspace',
  workspaceId: 'ws-1',
  path: 'a.ts',
  name: 'a.ts',
  isDirty: false,
  isVirtual: false,
}

function fakeHost() {
  const manager = {
    mountPane: vi.fn(),
    unmountPane: vi.fn(),
    layoutPane: vi.fn(),
    getRawEditor: vi.fn(() => null),
    showBuffer: vi.fn(() => false),
  }
  const documents = { onDidOpen: vi.fn(() => () => {}) }
  return { manager, host: { manager, documents } as unknown as EditorHost }
}

beforeEach(() => {
  vi.stubGlobal('ResizeObserver', FakeResizeObserver)
  resetWindowPaneStoreForTests()
  activateEditorBuffer(buffer, ROOT_PANE_ID)
})

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

describe('EditorSurface', () => {
  it('mounts its pane into the editor viewport and unmounts it with the surface', () => {
    const { manager, host } = fakeHost()

    const view = render(
      <EditorSurface paneId={ROOT_PANE_ID} bufferId="b1" host={host} showToolbar={false} />,
    )

    const viewport = view.container.querySelector('[data-monaco-editor-scroll]')
    expect(manager.mountPane).toHaveBeenCalledWith(ROOT_PANE_ID, viewport)
    view.unmount()
    expect(manager.unmountPane).toHaveBeenCalledWith(ROOT_PANE_ID)
  })

  it.each([
    ['an active surface', true, `${ROOT_PANE_ID}:b1`],
    ['an inactive surface', false, null],
  ])('publishes the view key for %s', (_name, isActiveSurface, expected) => {
    useEditorStateStore.getState().actions.setActiveEditorViewKey(null)
    const { host } = fakeHost()

    render(
      <EditorSurface
        paneId={ROOT_PANE_ID}
        bufferId="b1"
        host={host}
        showToolbar={false}
        isActiveSurface={isActiveSurface}
      />,
    )

    expect(useEditorStateStore.getState().activeEditorViewKey).toBe(expected)
  })
})
