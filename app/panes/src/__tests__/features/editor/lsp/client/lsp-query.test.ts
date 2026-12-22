import { describe, expect, it, vi } from 'vitest'
import type * as Monaco from 'monaco-editor'

const { request, flushChange } = vi.hoisted(() => ({
  request: vi.fn(async () => ({ ok: true })),
  flushChange: vi.fn(async () => {}),
}))
vi.mock('@/features/editor/lsp/client/lsp-client', () => ({
  LspClient: { getInstance: () => ({ request, flushChange }) },
}))

import { documentUri } from '@/features/editor/documents/registry/document-ref'
import { query } from '@/features/editor/lsp/client/lsp-query'
import { workspaceRef, type DocumentRef } from '@/lib/api/document/documents'
import {
  expectMigratingShown,
  expectReported,
  migratingRefusal,
  refusal,
  watchToasts,
} from '@/__tests__/__fixtures__/daemon/reports'

const modelOf = (doc: DocumentRef) =>
  ({ uri: { toString: () => documentUri(doc) } }) as unknown as Monaco.editor.ITextModel
const token = {
  isCancellationRequested: false,
  onCancellationRequested: () => ({ dispose: () => {} }),
} as unknown as Monaco.CancellationToken

describe('query', () => {
  it('asks the language server of the model’s own workspace', async () => {
    const answer = await query(
      modelOf(workspaceRef('ws-1', 'src/a.ts')),
      { route: 'hover', body: {} },
      token,
    )

    expect(answer?.target).toEqual({ wsId: 'ws-1', path: 'src/a.ts' })
    expect(request).toHaveBeenCalledWith('ws-1', 'hover', { path: 'src/a.ts' }, expect.anything())
  })

  it('answers null for a document outside every workspace, asking nothing', async () => {
    request.mockClear()

    expect(
      await query(
        modelOf({ authority: 'host', path: '/tmp/a.ts' }),
        { route: 'hover', body: {} },
        token,
      ),
    ).toBeNull()
    expect(request).not.toHaveBeenCalled()
  })

  it.each([
    [
      'refuses',
      () => refusal('no language server for .ts', 'unavailable'),
      (toasts: ReturnType<typeof watchToasts>) =>
        expectReported(toasts, 'Rename failed', 'no language server for .ts'),
    ],
    [
      'refuses while it migrates',
      () => migratingRefusal(),
      (toasts: ReturnType<typeof watchToasts>) => expectMigratingShown(toasts),
    ],
  ])('a user-invoked query the daemon %s is surfaced', async (_case, rejection, expectSurfaced) => {
    const toasts = watchToasts()
    request.mockRejectedValueOnce(rejection())
    const doc = workspaceRef('ws-1', 'src/a.ts')

    const answer = await query(
      modelOf(doc),
      { route: 'rename', body: {}, surface: 'Rename failed' },
      token,
    )

    expect(answer).toBeNull()
    expectSurfaced(toasts)
  })
})
