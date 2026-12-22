import { act, renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it } from 'vitest'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import type { EditorContent } from '@/features/panes/types/editor/editor-content'
import { useRenderedPaneBuffers } from '@/features/tabs/hooks/tab/use-rendered-pane-buffers'

function buffer(id: string, overrides: Partial<EditorContent> = {}): EditorContent {
  return {
    id,
    type: 'editor',
    authority: 'workspace',
    path: `${id}.ts`,
    name: `${id}.ts`,
    workspaceId: 'w1',
    isDirty: false,
    isVirtual: false,
    ...overrides,
  }
}

beforeEach(() => {
  resetWindowPaneStoreForTests()
  windowPaneStore.setState({ buffers: [buffer('a'), buffer('b')] })
})

describe('useRenderedPaneBuffers', () => {
  it('returns the pane buffers in pane order and skips unknown ids', () => {
    const { result } = renderHook(() => useRenderedPaneBuffers(['b', 'gone', 'a']))

    expect(result.current.map((b) => b.id)).toEqual(['b', 'a'])
  })

  it.each([
    ['keeps the same list while only unrendered fields change', { workspaceId: 'w2' }, true],
    ['follows a rendered field change', { name: 'renamed.ts' }, false],
  ])('%s', (_name, change, sameList) => {
    const { result } = renderHook(() => useRenderedPaneBuffers(['a']))
    const first = result.current

    act(() => windowPaneStore.setState({ buffers: [buffer('a', change), buffer('b')] }))

    expect(result.current === first).toBe(sameList)
  })
})
