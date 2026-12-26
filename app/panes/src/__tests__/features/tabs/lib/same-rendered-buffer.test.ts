import { describe, expect, it } from 'vitest'
import { sameRenderedBuffer } from '@/features/tabs/lib/same-rendered-buffer'
import type { EditorContent } from '@/features/panes/types/editor/editor-content'

const base: EditorContent = {
  id: 'b1',
  type: 'editor',
  authority: 'workspace',
  path: 'a.ts',
  name: 'a.ts',
  workspaceId: 'w1',
  isDirty: false,
  isVirtual: false,
}

describe('sameRenderedBuffer', () => {
  it('treats the same object as unchanged', () => {
    expect(sameRenderedBuffer(base, base)).toBe(true)
  })

  it.each([
    ['id', { id: 'b2' }],
    ['name', { name: 'b.ts' }],
    ['path', { path: 'b.ts' }],
    ['pinned', { isPinned: true }],
    ['preview', { isPreview: true }],
    ['uncloseable', { isUncloseable: true }],
    ['dirty', { isDirty: true }],
  ])('sees a different %s', (_name, change) => {
    expect(sameRenderedBuffer(base, { ...base, ...change })).toBe(false)
  })

  it('ignores fields that are not rendered', () => {
    expect(sameRenderedBuffer(base, { ...base, workspaceId: 'w2' })).toBe(true)
  })
})
