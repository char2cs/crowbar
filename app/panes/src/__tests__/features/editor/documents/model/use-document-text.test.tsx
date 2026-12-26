import { act, render, screen } from '@testing-library/react'
import { afterEach, beforeAll, beforeEach, describe, expect, it, vi } from 'vitest'

const { readDocument } = vi.hoisted(() => ({ readDocument: vi.fn() }))
vi.mock('@/lib/api/document/documents', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/lib/api/document/documents')>()),
  readDocument,
}))

import { MONACO_LOAD_MS } from '@/__tests__/__fixtures__/editor/documents'
import { workspaceRef, type DocumentRef } from '@/lib/api/document/documents'
import { replaceDocumentText } from '@/features/editor/documents/model/document-text'
import { useDocumentText } from '@/features/editor/documents/model/use-document-text'
import { openDocument } from '@/features/editor/documents/open/open-document'
import { loadEditorHost } from '@/features/editor/host/editor-host'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'

beforeAll(() => loadEditorHost(), MONACO_LOAD_MS)

let renders = 0

function Reader({ doc }: { doc: DocumentRef | null }) {
  renders += 1
  return <output>{useDocumentText(doc) ?? 'not open'}</output>
}

async function open(path: string, text: string): Promise<DocumentRef> {
  const ref = workspaceRef('ws-1', path)
  readDocument.mockResolvedValueOnce({ ref, text })
  await openDocument(ref)
  return ref
}

beforeEach(() => {
  resetWindowPaneStoreForTests()
  readDocument.mockReset()
  renders = 0
})

afterEach(() => {
  vi.useRealTimers()
})

function replaceInBursts(ref: DocumentRef, count: number) {
  for (let i = 1; i <= count; i++) {
    act(() => replaceThenAdvance(ref, `edit ${i}`))
  }
}

function replaceThenAdvance(ref: DocumentRef, text: string) {
  replaceDocumentText(ref, text)
  vi.advanceTimersByTime(7)
}

describe('useDocumentText', () => {
  it.each([
    ['the open text at once', 'a.md', 'first'],
    ['null for a document that is not open', 'closed.md', 'not open'],
  ])('shows %s', async (_label, path, expected) => {
    await open('a.md', 'first')

    render(<Reader doc={workspaceRef('ws-1', path)} />)

    expect(screen.getByRole('status')).toHaveTextContent(expected)
  })

  it('follows a replacement within 150 ms', async () => {
    const ref = await open('a.md', 'first')
    vi.useFakeTimers()
    render(<Reader doc={ref} />)

    act(() => replaceDocumentText(ref, 'second'))
    act(() => vi.advanceTimersByTime(150))

    expect(screen.getByRole('status')).toHaveTextContent('second')
  })

  it('renders at most twice for 20 replacements inside 150 ms', async () => {
    const ref = await open('a.md', 'first')
    vi.useFakeTimers()
    render(<Reader doc={ref} />)
    renders = 0

    replaceInBursts(ref, 20)
    act(() => vi.advanceTimersByTime(300))

    expect(renders).toBeLessThanOrEqual(2)
    expect(screen.getByRole('status')).toHaveTextContent('edit 20')
  })
})
