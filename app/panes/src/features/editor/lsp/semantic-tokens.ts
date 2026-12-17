import { CancellationTokenSource } from 'monaco-editor/esm/vs/editor/editor.api.js'
import type * as Monaco from 'monaco-editor'
import { SEMANTIC_TOKEN_LEGEND } from '../monaco/semantic-tokens-legend'
import { query } from './lsp-query'
import { toLspRange } from './lsp-to-monaco'

interface WireTokens {
  resultId?: string
  data: number[]
}
interface WireDelta {
  resultId?: string
  edits: { start: number; deleteCount: number; data?: number[] }[]
}

function noServerTokens(): Error {
  const error = new Error('Canceled')
  error.name = 'Canceled'
  return error
}

function toMonacoTokensEdit(edit: WireDelta['edits'][number]): Monaco.languages.SemanticTokensEdit {
  return {
    start: edit.start,
    deleteCount: edit.deleteCount,
    data: edit.data ? Uint32Array.from(edit.data) : undefined,
  }
}

function toMonacoTokens(
  result: WireTokens | WireDelta,
): Monaco.languages.SemanticTokens | Monaco.languages.SemanticTokensEdits {
  if ('edits' in result) {
    return { resultId: result.resultId, edits: result.edits.map(toMonacoTokensEdit) }
  }
  return { resultId: result.resultId, data: Uint32Array.from(result.data) }
}

interface ViewportFill {
  versionId: number
  range: string
  tokens: Monaco.languages.SemanticTokens | null
  cancel: CancellationTokenSource
}

const pendingFull = new Map<string, ViewportFill | null>()

function dropFill(uri: string): void {
  pendingFull.get(uri)?.cancel.dispose(true)
  pendingFull.delete(uri)
}

export const lspDocumentSemanticTokensProvider: Monaco.languages.DocumentSemanticTokensProvider = {
  getLegend: () => SEMANTIC_TOKEN_LEGEND,
  async provideDocumentSemanticTokens(model, lastResultId, token) {
    const uri = model.uri.toString()
    pendingFull.set(uri, null)
    try {
      const body = lastResultId ? { previousResultId: lastResultId } : {}
      const response = await query<WireTokens | WireDelta>(
        model,
        { route: 'semanticTokens', body },
        token,
      )
      if (!response?.result) throw noServerTokens()
      return toMonacoTokens(response.result)
    } finally {
      dropFill(uri)
    }
  },
  releaseDocumentSemanticTokens() {},
}

export function lspViewportTokens(
  model: Monaco.editor.ITextModel,
  range: Monaco.IRange,
  onReady: () => void,
): Monaco.languages.SemanticTokens | null {
  const uri = model.uri.toString()
  if (!pendingFull.has(uri)) return null
  const versionId = model.getVersionId()
  const key = `${range.startLineNumber}:${range.endLineNumber}`
  const fill = pendingFull.get(uri)
  const isCurrent = fill?.versionId === versionId && fill.range === key
  if (isCurrent) return fill.tokens

  fill?.cancel.dispose(true)
  const next: ViewportFill = {
    versionId,
    range: key,
    tokens: null,
    cancel: new CancellationTokenSource(),
  }
  pendingFull.set(uri, next)
  void query<WireTokens>(
    model,
    { route: 'semanticTokensRange', body: { range: toLspRange(range) } },
    next.cancel.token,
  ).then((response) => {
    if (pendingFull.get(uri) !== next || !response?.result) return
    next.tokens = { data: Uint32Array.from(response.result.data) }
    onReady()
  })
  return null
}
