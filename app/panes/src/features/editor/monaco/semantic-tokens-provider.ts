import { editor, languages, type Range } from 'monaco-editor/esm/vs/editor/editor.api.js'
import { onGrammarReady } from '@/features/editor/lib/grammar/shiki-grammars'
import { lspViewportTokens } from '@/features/editor/lsp/provider/semantic-tokens'
import { getLanguageIdFromPath } from '@/features/editor/lib/grammar/language-id'
import { SEMANTIC_TOKEN_LEGEND, encodeShikiTokens } from './theme/semantic-tokens-legend'
import { shikiTokensInRange } from './theme/shiki-token'

const EMPTY: languages.SemanticTokens = { data: new Uint32Array(0) }
const FIRST_LINE_NUMBER = 1

class ViewportSemanticTokens implements languages.DocumentRangeSemanticTokensProvider {
  private readonly listeners = new Set<() => void>()
  private registered = false

  readonly fireChange = (): void => {
    for (const listener of [...this.listeners]) listener()
  }

  readonly onDidChange = (listener: () => void): { dispose(): void } => {
    this.listeners.add(listener)
    return { dispose: () => void this.listeners.delete(listener) }
  }

  getLegend(): languages.SemanticTokensLegend {
    return SEMANTIC_TOKEN_LEGEND
  }

  provideDocumentRangeSemanticTokens(
    model: editor.ITextModel,
    range: Range,
  ): languages.SemanticTokens {
    const fromServer = lspViewportTokens(model, range, this.fireChange)
    if (fromServer) return fromServer
    const languageId = getLanguageIdFromPath(model.uri.path)
    if (!languageId) return EMPTY
    return this.shikiForRange(model, languageId, range)
  }

  register(): void {
    if (this.registered) return
    this.registered = true
    onGrammarReady(this.fireChange)
    languages.registerDocumentRangeSemanticTokensProvider('*', this)
  }

  private shikiForRange(
    model: editor.ITextModel,
    languageId: string,
    range: Range,
  ): languages.SemanticTokens {
    const rows = {
      start: range.startLineNumber - FIRST_LINE_NUMBER,
      end: range.endLineNumber - FIRST_LINE_NUMBER,
    }
    const tokens = shikiTokensInRange(model, languageId, rows, this.fireChange)
    if (!tokens || tokens.length === 0) return EMPTY
    return { data: encodeShikiTokens(tokens) }
  }
}

const viewportSemanticTokens = new ViewportSemanticTokens()

export function registerViewportSemanticTokens(): void {
  viewportSemanticTokens.register()
}
