import { beforeEach, describe, expect, it, vi } from 'vitest'

const { request, flushChange } = vi.hoisted(() => ({
  request: vi.fn(),
  flushChange: vi.fn(async () => {}),
}))
vi.mock('@/features/editor/lsp/lsp-client', () => ({
  LspClient: { getInstance: () => ({ request, flushChange }) },
}))

import { formatDocumentWithLsp } from '@/features/editor/lsp/format-buffer'
import { useSettingsStore } from '@/features/settings/store'
import { workspaceRef } from '@/lib/api/documents'
import { expectReported, refusal, watchToasts } from '@/__tests__/__fixtures__/reports'

const DOC = workspaceRef('ws-1', 'src/a.ts')
const WORD = { start: { line: 0, character: 0 }, end: { line: 0, character: 3 } }

beforeEach(() => {
  request.mockReset()
  flushChange.mockClear()
})

describe('formatDocumentWithLsp', () => {
  it('flushes pending edits, asks the server with the editor tab size and applies its edits', async () => {
    request.mockResolvedValue([{ range: WORD, newText: 'let' }])

    const formatted = await formatDocumentWithLsp(DOC, 'var x')

    expect(formatted).toBe('let x')
    expect(flushChange).toHaveBeenCalledWith('ws-1', 'src/a.ts')
    expect(request).toHaveBeenCalledWith('ws-1', 'formatting', {
      path: 'src/a.ts',
      options: { tabSize: useSettingsStore.getState().settings.tabSize, insertSpaces: true },
    })
  })

  it.each([
    ['a document outside every workspace', { authority: 'host', path: '/tmp/a.ts' } as const, []],
    ['a server with no answer', DOC, null],
    ['no edits', DOC, []],
    ['edits that change nothing', DOC, [{ range: WORD, newText: 'var' }]],
  ])('leaves %s as it is', async (_name, doc, edits) => {
    request.mockResolvedValue(edits)

    expect(await formatDocumentWithLsp(doc, 'var x')).toBeNull()
  })

  it('reports a failed format and leaves the text as it is', async () => {
    const toasts = watchToasts()
    request.mockRejectedValue(refusal('gopls exited', 'failed_dependency'))

    expect(await formatDocumentWithLsp(DOC, 'var x')).toBeNull()
    expectReported(toasts, 'Format the document', 'gopls exited')
  })
})
