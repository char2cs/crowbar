import { beforeEach, describe, expect, it, vi } from 'vitest'

const { client, report } = vi.hoisted(() => ({
  client: { flushChange: vi.fn(), request: vi.fn() },
  report: vi.fn(),
}))
vi.mock('@/features/editor/lsp/client/lsp-client', () => ({
  LspClient: { getInstance: () => client },
}))
vi.mock('@/lib/errors/report', () => ({ report }))

import { formatDocumentWithLsp } from '@/features/editor/lsp/edit/format-buffer'
import { useSettingsStore } from '@/features/settings/stores/settings-store'
import { workspaceRef } from '@/lib/api/document/documents'

const REF = workspaceRef('ws-1', 'a.ts')
const edit = (newText: string) => ({
  range: { start: { line: 0, character: 0 }, end: { line: 0, character: 1 } },
  newText,
})

beforeEach(() => {
  vi.clearAllMocks()
  client.flushChange.mockResolvedValue(undefined)
})

describe('formatDocumentWithLsp', () => {
  it('does not format host documents', async () => {
    expect(await formatDocumentWithLsp({ authority: 'host', path: '/a.ts' }, 'x')).toBeNull()
    expect(client.request).not.toHaveBeenCalled()
  })

  it('flushes pending changes, then asks for formatting with the tab size', async () => {
    client.request.mockResolvedValue([edit('Y')])
    await formatDocumentWithLsp(REF, 'x')
    expect(client.flushChange).toHaveBeenCalledWith('ws-1', 'a.ts')
    expect(client.request).toHaveBeenCalledWith('ws-1', 'formatting', {
      path: 'a.ts',
      options: { tabSize: useSettingsStore.getState().settings.tabSize, insertSpaces: true },
    })
  })

  it('returns the text with the edits applied', async () => {
    client.request.mockResolvedValue([edit('Y')])
    expect(await formatDocumentWithLsp(REF, 'x = 1')).toBe('Y = 1')
  })

  it.each([
    ['no edits', []],
    ['no answer', null],
    ['edits that change nothing', [edit('x')]],
  ])('returns null for %s', async (_name, edits) => {
    client.request.mockResolvedValue(edits)
    expect(await formatDocumentWithLsp(REF, 'x = 1')).toBeNull()
    expect(report).not.toHaveBeenCalled()
  })

  it('reports a failed request and returns null', async () => {
    const failure = new Error('server down')
    client.request.mockRejectedValue(failure)
    expect(await formatDocumentWithLsp(REF, 'x')).toBeNull()
    expect(report).toHaveBeenCalledWith(failure, { action: 'Format the document' })
  })
})
