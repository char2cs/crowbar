import { act, renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it } from 'vitest'
import {
  usePaneActiveBufferId,
  usePaneDocumentSelector,
} from '@/features/editor/hooks/controller/use-pane-active-buffer'
import { documentRefOf } from '@/features/editor/documents/registry/document-ref'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { ROOT_PANE_ID } from '@/features/panes/lib/pane-constants'
import {
  activateEditorBuffer,
  resetWindowPaneStoreForTests,
} from '@/__tests__/__fixtures__/panes/window-pane-store'
import type { EditorContent } from '@/features/panes/types/editor/editor-content'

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

beforeEach(() => resetWindowPaneStoreForTests())

describe('use-pane-active-buffer', () => {
  it('finds nothing before a tab is active', () => {
    const { result } = renderHook(() => usePaneActiveBufferId(ROOT_PANE_ID))
    expect(result.current).toBeNull()
  })

  it('follows the active editor tab of the pane', () => {
    const id = renderHook(() => usePaneActiveBufferId(ROOT_PANE_ID))

    act(() => activateEditorBuffer(buffer, ROOT_PANE_ID))

    expect(id.result.current).toBe('b1')
  })

  it.each([
    ['a buffer with a path', buffer, true],
    ['a buffer without a path', { ...buffer, path: '' }, false],
  ])('selects the document of %s', (_name, content, selected) => {
    activateEditorBuffer(content, ROOT_PANE_ID)
    const { result } = renderHook(() => usePaneDocumentSelector(ROOT_PANE_ID))

    const picked = result.current(windowPaneStore.getState())

    expect(picked).toEqual(selected ? { doc: documentRefOf(content) } : null)
  })
})
