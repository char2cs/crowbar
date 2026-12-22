import { act, renderHook } from '@testing-library/react'
import { beforeAll, beforeEach, describe, expect, it } from 'vitest'
import { MONACO_LOAD_MS, openTestDocument } from '@/__tests__/__fixtures__/editor/documents'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import { documentUri } from '@/features/editor/documents/registry/document-ref'
import { useDocumentOpen } from '@/features/editor/documents/open/use-document-open'
import { getEditorHost, loadEditorHost } from '@/features/editor/host/editor-host'
import { workspaceRef } from '@/lib/api/document/documents'

beforeAll(() => loadEditorHost(), MONACO_LOAD_MS)

beforeEach(() => resetWindowPaneStoreForTests())

describe('useDocumentOpen', () => {
  it.each([
    ['is false without a uri', async () => null, false],
    [
      'is false for a document that is not open',
      async () => documentUri(workspaceRef('ws-1', 'x.md')),
      false,
    ],
    [
      'is true for an open document',
      async () => {
        const ref = workspaceRef('ws-1', 'open.md')
        await openTestDocument(ref, 'text')
        return documentUri(ref)
      },
      true,
    ],
  ])('%s', async (_, uriAfterSetup, expected) => {
    const uri = await uriAfterSetup()
    const { result } = renderHook(() => useDocumentOpen(uri))
    expect(result.current).toBe(expected)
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
