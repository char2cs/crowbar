import { describe, expect, it, vi } from 'vitest'

vi.mock('@/features/editor/components/editor-surface', () => ({ surface: 'monaco' }))
vi.mock('@/features/editor/markdown/view/markdown-editor-pane', () => ({ surface: 'plate' }))

import {
  loadEditorSurface,
  loadMarkdownEditorPane,
} from '@/features/panes/lib/buffer/editor-surface-loader'

describe('surface loaders', () => {
  it('load their own chunk', async () => {
    expect(await loadEditorSurface()).toMatchObject({ surface: 'monaco' })
    expect(await loadMarkdownEditorPane()).toMatchObject({ surface: 'plate' })
  })
})
