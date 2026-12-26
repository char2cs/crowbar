import type { StateStack } from 'shiki/textmate'
import type { HastRoot } from './hast-root'
import { grammarFor, readyLanguageIds } from '@/features/editor/lib/grammar/shiki-grammars'
import type { ShikiGrammar } from '@/features/editor/lib/grammar/shiki-grammar'

const TEXT = 'text'

const HLJS_STRING = 'hljs-string'

const HLJS_VARIABLE = 'hljs-variable'

const HLJS_TITLE = 'hljs-title'

const CLASS_SUFFIX = 'class_'

const SCOPE_CLASSES: [prefix: string, classes: string[]][] = [
  ['comment', ['hljs-comment']],
  ['string.regexp', ['hljs-regexp']],
  ['string', [HLJS_STRING]],
  ['constant.numeric', ['hljs-number']],
  ['constant.language', ['hljs-literal']],
  ['constant.character', [HLJS_STRING]],
  ['constant', [HLJS_VARIABLE]],
  ['variable.language', [HLJS_VARIABLE, 'language_']],
  ['variable.other.constant', [HLJS_VARIABLE]],
  ['keyword', ['hljs-keyword']],
  ['storage', ['hljs-keyword']],
  ['support.function', ['hljs-built_in']],
  ['support.type', ['hljs-type']],
  ['support.class', [HLJS_TITLE, CLASS_SUFFIX]],
  ['support.constant', ['hljs-built_in']],
  ['entity.name.function', [HLJS_TITLE, 'function_']],
  ['entity.name.type', [HLJS_TITLE, CLASS_SUFFIX]],
  ['entity.name.class', [HLJS_TITLE, CLASS_SUFFIX]],
  ['entity.other.inherited-class', [HLJS_TITLE, CLASS_SUFFIX, 'inherited__']],
  ['entity.name.tag', ['hljs-name']],
  ['entity.other.attribute-name', ['hljs-attr']],
  ['entity.name.section', ['hljs-section']],
  ['markup.heading', ['hljs-section']],
  ['markup.bold', ['hljs-strong']],
  ['markup.italic', ['hljs-emphasis']],
  ['markup.inserted', ['hljs-addition']],
  ['markup.deleted', ['hljs-deletion']],
  ['markup.quote', ['hljs-quote']],
  ['markup.list', ['hljs-bullet']],
  ['meta.preprocessor', ['hljs-meta']],
  ['punctuation.definition.comment', ['hljs-comment']],
  ['punctuation.definition.string', [HLJS_STRING]],
]

const classesForScope = (scope: string): string[] | undefined =>
  SCOPE_CLASSES.find(([prefix]) => scope === prefix || scope.startsWith(`${prefix}.`))?.[1]

function classesForScopes(scopes: readonly string[]): string[] {
  for (const scope of [...scopes].reverse()) {
    const classes = classesForScope(scope)
    if (classes) return classes
  }
  return []
}

type HastChild = HastRoot['children'][number]

type Token = ReturnType<ShikiGrammar['tokenizeLine']>['tokens'][number]

function tokenToHast(line: string, token: Token): HastChild | null {
  const value = line.slice(token.startIndex, token.endIndex)
  if (!value) return null
  const className = classesForScopes(token.scopes)
  if (className.length === 0) return { type: TEXT, value }
  return {
    type: 'element',
    tagName: 'span',
    properties: { className },
    children: [{ type: TEXT, value }],
  }
}

const lineToHast = (line: string, tokens: readonly Token[]): HastChild[] =>
  tokens.map((token) => tokenToHast(line, token)).filter((child) => child !== null)

interface TokenizedLine {
  line: string
  hast: HastChild[]
  stack: StateStack
}

interface TokenizedBlock {
  grammar: ShikiGrammar
  lines: TokenizedLine[]
}

function tokenizeLines(
  grammar: ShikiGrammar,
  code: string,
  previous: readonly TokenizedLine[],
): TokenizedLine[] {
  let reusing = true
  return code.split('\n').reduce<TokenizedLine[]>((lines, line, index) => {
    const kept = previous[index]
    reusing &&= kept?.line === line
    const stack = lines[index - 1]?.stack ?? null
    lines.push(reusing && kept ? kept : tokenizeFresh(grammar, line, stack))
    return lines
  }, [])
}

function tokenizeFresh(
  grammar: ShikiGrammar,
  line: string,
  stack: StateStack | null,
): TokenizedLine {
  const { tokens, ruleStack } = grammar.tokenizeLine(line, stack)
  return { line, hast: lineToHast(line, tokens), stack: ruleStack }
}

const joinLines = (lines: readonly TokenizedLine[]): HastChild[] =>
  lines.flatMap(({ hast }, index) =>
    index > 0 ? [{ type: TEXT, value: '\n' } as const, ...hast] : hast,
  )

class BlockTokenizer {
  private last: TokenizedBlock | null = null

  tokenize(grammar: ShikiGrammar, code: string): HastRoot {
    const previous = this.last?.grammar === grammar ? this.last.lines : []
    const lines = tokenizeLines(grammar, code, previous)
    this.last = { grammar, lines }
    return { type: 'root', children: joinLines(lines) }
  }
}

const EMPTY: HastRoot = { type: 'root', children: [] }

class ShikiLowlight {
  private readonly blockTokenizer = new BlockTokenizer()

  highlight(lang: string, code: string): HastRoot {
    const grammar = grammarFor(lang)
    return grammar ? this.blockTokenizer.tokenize(grammar, code) : EMPTY
  }

  highlightAuto(_code: string): HastRoot {
    return EMPTY
  }

  listLanguages(): string[] {
    return readyLanguageIds()
  }
}

export const createShikiLowlight = () => new ShikiLowlight()
