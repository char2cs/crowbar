import { act, renderHook } from '@testing-library/react'
import { beforeAll, beforeEach, describe, expect, it } from 'vitest'
import { MONACO_LOAD_MS, openTestDocument } from '@/__tests__/__fixtures__/documents'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/window-pane-store'
import { documentUri } from '@/features/editor/documents/document-ref'
import { useDocumentOpen } from '@/features/editor/documents/use-document-open'
import { getEditorHost, loadEditorHost } from '@/features/editor/host/editor-host'
import { workspaceRef } from '@/lib/api/documents'

beforeAll(() => loadEditorHost(), MONACO_LOAD_MS)

beforeEach(() => resetWindowPaneStoreForTests())

describe('useDocumentOpen', () => {
  it('is false without a uri', () => {
    const { result } = renderHook(() => useDocumentOpen(null))
    expect(result.current).toBe(false)
  })

  it('is false for a document that is not open', () => {
    const { result } = renderHook(() => useDocumentOpen(documentUri(workspaceRef('ws-1', 'x.md'))))
    expect(result.current).toBe(false)
  })

  it('is true for an open document', async () => {
    const ref = workspaceRef('ws-1', 'open.md')
    await openTestDocument(ref, 'text')
    const { result } = renderHook(() => useDocumentOpen(documentUri(ref)))
    expect(result.current).toBe(true)
  })

  it('flips to true when the document opens later', async () => {
    const ref = workspaceRef('ws-1', 'later.md')
    const { result } = renderHook(() => useDocumentOpen(documentUri(ref)))
    expect(result.current).toBe(false)

    await act(async () => {
      getEditorHost()?.documents.open(ref, 'plaintext', 'text', 'text')
    })

    expect(result.current).toBe(true)
  })
})
