import { describe, expect, it, vi } from 'vitest'

vi.mock('@/features/editor/components/editor-surface', () => ({ surface: 'monaco' }))
vi.mock('@/features/editor/markdown/plate/view/markdown-editor-pane', () => ({ surface: 'plate' }))

import {
  loadEditorSurface,
  loadMarkdownEditorPane,
  preloadEditorFor,
} from '@/features/panes/lib/buffer/editor-surface-loader'

describe('preloadEditorFor', () => {
  it.each([
    ['src/a.ts', 'monaco'],
    ['notes/README.md', 'plate'],
  ])('loads the surface that edits %s', async (path, surface) => {
    expect(await preloadEditorFor(path)).toMatchObject({ surface })
  })
})

describe('surface loaders', () => {
  it('load their own chunk', async () => {
    expect(await loadEditorSurface()).toMatchObject({ surface: 'monaco' })
    expect(await loadMarkdownEditorPane()).toMatchObject({ surface: 'plate' })
  })
})
