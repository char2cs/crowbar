import type { StateStack } from 'shiki/textmate'
import { grammarFor } from '@/features/editor/lib/grammar/shiki-grammars'
import type { ShikiGrammar } from '@/features/editor/lib/grammar/shiki-grammar'
import { toMonacoLanguageId } from '../language/language'
import { scopeCategory, SHIKI_CATEGORY, structuralScopeCategory } from './scope-category'

export interface ShikiToken {
  category: (typeof SHIKI_CATEGORY)[keyof typeof SHIKI_CATEGORY]
  row: number
  start: number
  end: number
}

interface TokenizerModel {
  uri: { toString(): string }
  getLineCount(): number
  getLineContent(lineNumber: number): string
  getVersionId?(): number
  onDidChangeContent?(
    listener: (e: { changes: readonly { range: { startLineNumber: number } }[] }) => void,
  ): { dispose(): void }
  onWillDispose?(listener: () => void): { dispose(): void }
}

const MAX_LINE_LENGTH = 10_000
const TOKENIZE_TIME_LIMIT = 100
const MAX_ADVANCE_LINES = 1_000
const MAX_MODEL_STATES = 8
const PLAINTEXT_LANGUAGE = 'plaintext'

interface RowSource {
  grammar: ShikiGrammar
  getLine: (row: number) => string
  stacks: (StateStack | null)[]
}

interface TokenizeRequest extends RowSource {
  startRow: number
  endRow: number
  categorize: (scopes: readonly string[]) => ShikiToken['category'] | null
}

interface ModelState {
  languageId: string
  grammar: ShikiGrammar
  stacks: (StateStack | null)[]
  disposables: { dispose(): void }[]
  catchUpTimer: ReturnType<typeof setTimeout> | null
  disposed: boolean
  versionId: number | null
  watchesContent: boolean
}

function trimmedBounds(line: string, start: number, end: number): { start: number; end: number } {
  const text = line.slice(start, end)
  const leading = text.length - text.trimStart().length
  const trailing = text.length - text.trimEnd().length
  return { start: start + leading, end: end - trailing }
}

function tokensOfLine(
  request: TokenizeRequest,
  row: number,
  line: string,
  result: ReturnType<ShikiGrammar['tokenizeLine']>,
): ShikiToken[] {
  return result.tokens.flatMap((token) => {
    const category = request.categorize(token.scopes)
    if (category === null) return []
    const bounds = trimmedBounds(line, token.startIndex, Math.min(token.endIndex, line.length))
    return bounds.start >= bounds.end ? [] : [{ category, row, ...bounds }]
  })
}

function tokenizeRow(request: TokenizeRequest, row: number): ShikiToken[] {
  const { grammar, getLine, stacks } = request
  const line = getLine(row)
  const prev = stacks[row] ?? null
  if (line.length > MAX_LINE_LENGTH) {
    stacks[row + 1] = prev
    return []
  }
  const result = grammar.tokenizeLine(line, prev, TOKENIZE_TIME_LIMIT)
  stacks[row + 1] = result.ruleStack
  return tokensOfLine(request, row, line, result)
}

function tokenizeRows(request: TokenizeRequest): ShikiToken[] {
  const rowCount = Math.max(0, request.endRow - request.startRow + 1)
  return Array.from({ length: rowCount }, (_, offset) => request.startRow + offset).flatMap((row) =>
    tokenizeRow(request, row),
  )
}

function pushNextStack(source: RowSource): void {
  const { grammar, getLine, stacks } = source
  const row = stacks.length - 1
  const line = getLine(row)
  const prev = stacks[row] ?? null
  const tooLong = line.length > MAX_LINE_LENGTH
  stacks.push(tooLong ? prev : grammar.tokenizeLine(line, prev, TOKENIZE_TIME_LIMIT).ruleStack)
}

function advanceStacks(source: RowSource, targetRow: number, budget: number): boolean {
  let spent = 0
  while (source.stacks.length - 1 < targetRow && spent < budget) {
    pushNextStack(source)
    spent++
  }
  return source.stacks.length - 1 >= targetRow
}

function truncateStacks(
  state: ModelState,
  changes: readonly { range: { startLineNumber: number } }[],
): void {
  if (changes.length === 0) return
  const firstRow = Math.min(...changes.map((change) => change.range.startLineNumber - 1))
  if (state.stacks.length > firstRow + 1) state.stacks.length = firstRow + 1
}

function refreshedState(state: ModelState, versionId: number | null): ModelState {
  const stale = !state.watchesContent && state.versionId !== versionId
  if (!stale) return state
  state.stacks.length = 1
  state.versionId = versionId
  return state
}

class ShikiTokenizer {
  private readonly compiledLanguages = new Set<string>()
  private readonly modelStates = new Map<string, ModelState>()

  private disposeModelState(key: string): void {
    const state = this.modelStates.get(key)
    if (!state) return
    state.disposed = true
    if (state.catchUpTimer !== null) clearTimeout(state.catchUpTimer)
    for (const d of state.disposables) d.dispose()
    this.modelStates.delete(key)
  }

  private evictOldest(keep: string): void {
    if (this.modelStates.size <= MAX_MODEL_STATES) return
    const oldest = this.modelStates.keys().next().value
    if (oldest !== undefined && oldest !== keep) this.disposeModelState(oldest)
  }

  private createModelState(
    model: TokenizerModel,
    binding: { languageId: string; grammar: ShikiGrammar },
    versionId: number | null,
  ): ModelState {
    const key = model.uri.toString()
    const state: ModelState = {
      ...binding,
      stacks: [null],
      disposables: [],
      catchUpTimer: null,
      disposed: false,
      versionId,
      watchesContent: false,
    }
    const onChange = model.onDidChangeContent?.((e) => truncateStacks(state, e.changes))
    if (onChange) {
      state.disposables.push(onChange)
      state.watchesContent = true
    }
    const onDispose = model.onWillDispose?.(() => this.disposeModelState(key))
    if (onDispose) state.disposables.push(onDispose)
    this.modelStates.set(key, state)
    this.evictOldest(key)
    return state
  }

  private getModelState(
    model: TokenizerModel,
    languageId: string,
    grammar: ShikiGrammar,
  ): ModelState {
    const key = model.uri.toString()
    const versionId = model.getVersionId?.() ?? null
    const existing = this.modelStates.get(key)
    const sameBinding = existing?.languageId === languageId && existing.grammar === grammar
    if (existing && sameBinding) return refreshedState(existing, versionId)
    if (existing) this.disposeModelState(key)
    return this.createModelState(model, { languageId, grammar }, versionId)
  }

  private stepCatchUp(
    state: ModelState,
    model: TokenizerModel,
    targetRow: number,
    onReady: () => void,
  ): void {
    const target = Math.min(targetRow, model.getLineCount() - 1)
    const source = {
      grammar: state.grammar,
      getLine: (row: number) => model.getLineContent(row + 1),
      stacks: state.stacks,
    }
    if (advanceStacks(source, target, MAX_ADVANCE_LINES)) {
      onReady()
      return
    }
    state.catchUpTimer = setTimeout(() => this.runCatchUp(state, model, targetRow, onReady), 0)
  }

  private runCatchUp(
    state: ModelState,
    model: TokenizerModel,
    targetRow: number,
    onReady: () => void,
  ): void {
    state.catchUpTimer = null
    if (state.disposed) return
    try {
      this.stepCatchUp(state, model, targetRow, onReady)
    } catch {
      this.disposeModelState(model.uri.toString())
    }
  }

  private scheduleCatchUp(
    state: ModelState,
    model: TokenizerModel,
    targetRow: number,
    onReady: () => void,
  ): void {
    if (state.catchUpTimer !== null) return
    state.catchUpTimer = setTimeout(() => this.runCatchUp(state, model, targetRow, onReady), 0)
  }

  tokensInRange(
    model: TokenizerModel,
    languageId: string,
    rows: { start: number; end: number },
    onReady: () => void,
  ): ShikiToken[] | null {
    const grammar = grammarFor(languageId)
    if (!grammar) return null

    const start = Math.max(0, rows.start)
    const end = Math.min(rows.end, model.getLineCount() - 1)
    if (start > end) return null

    const state = this.getModelState(model, languageId, grammar)
    const source = {
      grammar: state.grammar,
      getLine: (row: number) => model.getLineContent(row + 1),
      stacks: state.stacks,
    }

    if (!this.compiledLanguages.has(languageId)) {
      this.compiledLanguages.add(languageId)
      this.scheduleCatchUp(state, model, end, onReady)
      return null
    }

    if (!advanceStacks(source, start, MAX_ADVANCE_LINES)) {
      this.scheduleCatchUp(state, model, start, onReady)
      return null
    }

    const categorize =
      toMonacoLanguageId(languageId) === PLAINTEXT_LANGUAGE
        ? structuralScopeCategory
        : scopeCategory
    return tokenizeRows({ ...source, startRow: start, endRow: end, categorize })
  }
}

const tokenizer = new ShikiTokenizer()

export function shikiTokensInRange(
  model: TokenizerModel,
  languageId: string,
  rows: { start: number; end: number },
  onReady: () => void,
): ShikiToken[] | null {
  return tokenizer.tokensInRange(model, languageId, rows, onReady)
}
