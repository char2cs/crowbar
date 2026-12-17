import type { HighlighterCore } from 'shiki/core'
import type {
  defaultJavaScriptRegexConstructor,
  JavaScriptRegexEngineOptions,
} from 'shiki/engine/javascript'
import type { BundledLanguage } from 'shiki/langs'
import type { ShikiGrammar } from '@/features/editor/lib/shiki-grammar'

const LOADING = 'loading'
const READY = 'ready'
const FAILED = 'failed'
const REGEX_RECURSION_LIMIT = 5

const REGEX_RULES = {
  allowOrphanBackrefs: true,
  asciiWordBoundaries: true,
  captureGroup: true,
  recursionLimit: REGEX_RECURSION_LIMIT,
  singleline: false,
}

type GrammarState = typeof LOADING | typeof READY | typeof FAILED
type Language =
  { status: typeof LOADING | typeof FAILED } | { status: typeof READY; grammar: ShikiGrammar }

const SHIKI_LANG_BY_LANGUAGE_ID: Record<string, string> = {
  javascriptreact: 'jsx',
  typescriptreact: 'tsx',
  embedded_template: 'erb',
  angular: 'angular-html',
  restructuredtext: 'rst',
}

export function regexEngineOptions(
  construct: typeof defaultJavaScriptRegexConstructor,
  target: 'ES2024' | 'ES2018' = supportsUnicodeSets() ? 'ES2024' : 'ES2018',
): JavaScriptRegexEngineOptions {
  return {
    forgiving: true,
    target,
    regexConstructor: (pattern) => construct(pattern, { target, rules: REGEX_RULES }),
  }
}

function supportsUnicodeSets(): boolean {
  try {
    return new RegExp('', 'v') instanceof RegExp
  } catch {
    return false
  }
}

async function buildHighlighter(): Promise<HighlighterCore> {
  const [{ createHighlighterCore }, javascript] = await Promise.all([
    import('shiki/core'),
    import('shiki/engine/javascript'),
  ])
  return createHighlighterCore({
    langs: [],
    engine: javascript.createJavaScriptRegexEngine(
      regexEngineOptions(javascript.defaultJavaScriptRegexConstructor),
    ),
  })
}

class GrammarRegistry {
  private readonly languages = new Map<string, Language>()
  private readonly readyListeners = new Set<(languageId: string) => void>()
  private highlighter: Promise<HighlighterCore> | null = null

  grammarFor(languageId: string): ShikiGrammar | null {
    const language = this.languages.get(languageId)
    if (!language) this.startLoad(languageId)
    return language?.status === READY ? language.grammar : null
  }

  stateOf(languageId: string): GrammarState | undefined {
    return this.languages.get(languageId)?.status
  }

  readyLanguageIds(): string[] {
    return [...this.languages].flatMap(([id, language]) => (language.status === READY ? [id] : []))
  }

  onReady(listener: (languageId: string) => void): () => void {
    this.readyListeners.add(listener)
    return () => {
      this.readyListeners.delete(listener)
    }
  }

  private startLoad(languageId: string): void {
    this.languages.set(languageId, { status: LOADING })
    void this.loadGrammar(SHIKI_LANG_BY_LANGUAGE_ID[languageId] ?? languageId).then(
      (grammar) => this.markReady(languageId, grammar),
      () => this.languages.set(languageId, { status: FAILED }),
    )
  }

  private markReady(languageId: string, grammar: ShikiGrammar): void {
    this.languages.set(languageId, { status: READY, grammar })
    for (const listener of this.readyListeners) listener(languageId)
  }

  private sharedHighlighter(): Promise<HighlighterCore> {
    this.highlighter ??= buildHighlighter().catch((error: unknown) => {
      this.highlighter = null
      throw error
    })
    return this.highlighter
  }

  private async loadGrammar(shikiLang: string): Promise<ShikiGrammar> {
    const [{ bundledLanguages }, shiki] = await Promise.all([
      import('shiki/langs'),
      this.sharedHighlighter(),
    ])
    if (!Object.hasOwn(bundledLanguages, shikiLang)) {
      throw new Error(`no shiki grammar: ${shikiLang}`)
    }
    await shiki.loadLanguage(bundledLanguages[shikiLang as BundledLanguage])
    return shiki.getLanguage(shikiLang)
  }
}

const registry = new GrammarRegistry()

export const grammarFor = (languageId: string): ShikiGrammar | null =>
  registry.grammarFor(languageId)

export const grammarStateOf = (languageId: string): GrammarState | undefined =>
  registry.stateOf(languageId)

export const readyLanguageIds = (): string[] => registry.readyLanguageIds()

export const onGrammarReady = (listener: (languageId: string) => void): (() => void) =>
  registry.onReady(listener)
