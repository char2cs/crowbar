import { act, renderHook } from '@testing-library/react'
import { beforeAll, beforeEach, describe, expect, it } from 'vitest'
import { MONACO_LOAD_MS, openTestDocument } from '@/__tests__/__fixtures__/documents'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/window-pane-store'
import { replaceDocumentText } from '@/features/editor/documents/document-text'
import { usePreviewSource } from '@/features/editor/documents/use-preview-source'
import { loadEditorHost } from '@/features/editor/host/editor-host'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { workspaceRef } from '@/lib/api/documents'

beforeAll(() => loadEditorHost(), MONACO_LOAD_MS)

beforeEach(() => resetWindowPaneStoreForTests())

const SOURCE = workspaceRef('ws-1', 'README.md')

describe('usePreviewSource', () => {
  it('reports nothing shown when no buffer matches', () => {
    const { result } = renderHook(() => usePreviewSource('missing'))
    expect(result.current).toEqual({ shown: false, doc: null, content: '' })
  })

  it('falls back to the preview snapshot while the source is not open', () => {
    const id = windowPaneStore.getState().bufferActions.openContent({
      type: 'markdownPreview',
      source: SOURCE,
      name: 'Preview',
      content: 'snapshot',
    })
    const { result } = renderHook(() => usePreviewSource(id))
    expect(result.current).toEqual({ shown: true, doc: SOURCE, content: 'snapshot' })
  })

  it('follows the live text of the open source document', async () => {
    await openTestDocument(SOURCE, 'live one')
    const id = windowPaneStore.getState().bufferActions.openContent({
      type: 'htmlPreview',
      source: SOURCE,
      name: 'Preview',
      content: 'snapshot',
    })
    const { result } = renderHook(() => usePreviewSource(id))
    expect(result.current.content).toBe('live one')

    await act(async () => replaceDocumentText(SOURCE, 'live two'))
    await act(async () => new Promise<void>((resolve) => requestAnimationFrame(() => resolve())))

    expect(result.current.content).toBe('live two')
  })

  it('reads an editor buffer through its own document', async () => {
    const id = await openTestDocument(SOURCE, 'editing')
    const { result } = renderHook(() => usePreviewSource(id))
    expect(result.current).toEqual({ shown: true, doc: SOURCE, content: 'editing' })
  })
})
