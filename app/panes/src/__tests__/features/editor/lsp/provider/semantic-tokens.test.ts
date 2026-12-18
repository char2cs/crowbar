import { beforeEach, describe, expect, it, vi } from 'vitest'
import type * as Monaco from 'monaco-editor'

vi.mock('@/features/editor/lsp/client/lsp-query', () => ({ query: vi.fn() }))
vi.mock('monaco-editor/esm/vs/editor/editor.api.js', () => ({
  CancellationTokenSource: class {
    token = { isCancellationRequested: false, onCancellationRequested: () => ({ dispose() {} }) }
    dispose(...cancel: unknown[]) {
      if (cancel[0]) this.token.isCancellationRequested = true
    }
  },
}))

import { query } from '@/features/editor/lsp/client/lsp-query'
import {
  lspDocumentSemanticTokensProvider,
  lspViewportTokens,
} from '@/features/editor/lsp/provider/semantic-tokens'

const mockQuery = vi.mocked(query)
const target = { wsId: 'ws1', path: 'main.go' }
const none = {
  isCancellationRequested: false,
  onCancellationRequested: () => ({ dispose() {} }),
} as unknown as Monaco.CancellationToken

function fakeModel(uri: string, versionId = 1): Monaco.editor.ITextModel {
  return {
    uri: { toString: () => uri },
    getVersionId: () => versionId,
  } as unknown as Monaco.editor.ITextModel
}

const viewport = { startLineNumber: 1, startColumn: 1, endLineNumber: 40, endColumn: 1 }

function full(model: Monaco.editor.ITextModel, lastResultId: string | null = null) {
  return Promise.resolve(
    lspDocumentSemanticTokensProvider.provideDocumentSemanticTokens(model, lastResultId, none),
  )
}

describe('lspDocumentSemanticTokensProvider', () => {
  beforeEach(() => {
    mockQuery.mockReset()
  })

  it.each([
    [
      'full',
      { resultId: '4', data: [0, 1, 2, 12, 0] },
      { resultId: '4', data: Uint32Array.from([0, 1, 2, 12, 0]) },
    ],
    [
      'delta',
      { resultId: '5', edits: [{ start: 3, deleteCount: 1, data: [8] }] },
      { resultId: '5', edits: [{ start: 3, deleteCount: 1, data: Uint32Array.from([8]) }] },
    ],
  ])('turns a %s result into Monaco tokens', async (kind, result, expected) => {
    mockQuery.mockResolvedValue({ target, result })

    expect(await full(fakeModel(`m://${kind}`))).toEqual(expected)
  })

  it.each([
    [null, {}],
    ['4', { previousResultId: '4' }],
  ])('with last result id %s asks the server for %j', async (lastResultId, body) => {
    mockQuery.mockResolvedValue({ target, result: { data: [] } })

    await full(fakeModel('m://ask'), lastResultId)

    expect(mockQuery).toHaveBeenCalledWith(
      expect.anything(),
      { route: 'semanticTokens', body },
      none,
    )
  })

  it('rejects as cancelled when no server offers tokens', async () => {
    mockQuery.mockResolvedValue({ target, result: null })

    await expect(full(fakeModel('m://none'))).rejects.toMatchObject({
      name: 'Canceled',
      message: 'Canceled',
    })
  })
})

describe('lspViewportTokens', () => {
  beforeEach(() => {
    mockQuery.mockReset()
  })

  it('only asks the server while the full request is in flight', async () => {
    const model = fakeModel('m://viewport')
    const onReady = vi.fn()
    expect(lspViewportTokens(model, viewport, onReady)).toBeNull()
    expect(mockQuery).not.toHaveBeenCalled()

    let finishFull!: (value: Awaited<ReturnType<typeof query>>) => void
    mockQuery.mockImplementation((_m, request) =>
      request.route === 'semanticTokens'
        ? new Promise((resolve) => (finishFull = resolve))
        : Promise.resolve({ target, result: { data: [0, 0, 3, 1, 0] } }),
    )
    const pending = full(model)
    await Promise.resolve()

    expect(lspViewportTokens(model, viewport, onReady)).toBeNull()
    await vi.waitFor(() => expect(onReady).toHaveBeenCalledOnce())
    expect(lspViewportTokens(model, viewport, onReady)?.data).toEqual(
      Uint32Array.from([0, 0, 3, 1, 0]),
    )
    expect(mockQuery).toHaveBeenCalledTimes(2)

    finishFull({ target, result: { data: [] } })
    await pending
    expect(lspViewportTokens(model, viewport, onReady)).toBeNull()
  })
})
