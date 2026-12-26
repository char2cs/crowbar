import type { SyntaxTokenKey } from '@/features/editor/palette/syntax-token-key'
import { SHIKI_CATEGORY } from './scope-category'
import type { ShikiToken } from './shiki-token'

const TOKEN_TYPE = {
  namespace: 'namespace',
  type: 'type',
  class: 'class',
  enum: 'enum',
  interface: 'interface',
  struct: 'struct',
  typeParameter: 'typeParameter',
  parameter: 'parameter',
  variable: 'variable',
  property: 'property',
  enumMember: 'enumMember',
  event: 'event',
  function: 'function',
  method: 'method',
  macro: 'macro',
  keyword: 'keyword',
  modifier: 'modifier',
  comment: 'comment',
  string: 'string',
  number: 'number',
  regexp: 'regexp',
  operator: 'operator',
  decorator: 'decorator',
  label: 'label',
  tag: 'tag',
  attribute: 'attribute',
} as const

type SemanticTokenType = (typeof TOKEN_TYPE)[keyof typeof TOKEN_TYPE]

const SEMANTIC_TOKEN_TYPES = Object.values(TOKEN_TYPE)

const SEMANTIC_TOKEN_MODIFIERS = [
  'readonly',
  'declaration',
  'definition',
  'static',
  'deprecated',
  'abstract',
  'async',
  'modification',
  'documentation',
  'defaultLibrary',
] as const

export const SEMANTIC_TOKEN_LEGEND = {
  tokenTypes: [...SEMANTIC_TOKEN_TYPES] as string[],
  tokenModifiers: [...SEMANTIC_TOKEN_MODIFIERS] as string[],
}

const PALETTE_GROUPS: ReadonlyArray<[SyntaxTokenKey, readonly SemanticTokenType[]]> = [
  [
    'type',
    [
      TOKEN_TYPE.namespace,
      TOKEN_TYPE.type,
      TOKEN_TYPE.class,
      TOKEN_TYPE.enum,
      TOKEN_TYPE.interface,
      TOKEN_TYPE.struct,
      TOKEN_TYPE.typeParameter,
    ],
  ],
  ['variable', [TOKEN_TYPE.parameter, TOKEN_TYPE.variable]],
  ['property', [TOKEN_TYPE.property, TOKEN_TYPE.event]],
  ['constant', [TOKEN_TYPE.enumMember, TOKEN_TYPE.label]],
  ['function', [TOKEN_TYPE.function, TOKEN_TYPE.method, TOKEN_TYPE.macro]],
  ['keyword', [TOKEN_TYPE.keyword, TOKEN_TYPE.modifier]],
  ['comment', [TOKEN_TYPE.comment]],
  ['string', [TOKEN_TYPE.string]],
  ['number', [TOKEN_TYPE.number]],
  ['regex', [TOKEN_TYPE.regexp]],
  ['operator', [TOKEN_TYPE.operator]],
  ['attribute', [TOKEN_TYPE.decorator, TOKEN_TYPE.attribute]],
  ['tag', [TOKEN_TYPE.tag]],
]

export const SEMANTIC_TOKEN_RULES: ReadonlyArray<[selector: string, key: SyntaxTokenKey]> = [
  ...PALETTE_GROUPS.flatMap(([key, types]) =>
    types.map((type): [string, SyntaxTokenKey] => [type, key]),
  ),
  ['variable.readonly', 'constant'],
]

const typeIndex = (type: SemanticTokenType) => SEMANTIC_TOKEN_TYPES.indexOf(type)
const READONLY = 1 << SEMANTIC_TOKEN_MODIFIERS.indexOf('readonly')
const TOKEN_FIELD_COUNT = 5
const NO_MODIFIERS = 0

function encodingOf(category: ShikiToken['category']): [number, number] {
  if (category === SHIKI_CATEGORY.constant) return [typeIndex(TOKEN_TYPE.variable), READONLY]
  return [typeIndex(category), NO_MODIFIERS]
}

export function encodeShikiTokens(tokens: readonly ShikiToken[]): Uint32Array {
  const data = new Uint32Array(tokens.length * TOKEN_FIELD_COUNT)
  let prevRow = 0
  let prevStart = 0
  let i = 0
  for (const t of tokens) {
    const [type, modifiers] = encodingOf(t.category)
    const deltaLine = t.row - prevRow
    data[i++] = deltaLine
    data[i++] = deltaLine === 0 ? t.start - prevStart : t.start
    data[i++] = t.end - t.start
    data[i++] = type
    data[i++] = modifiers
    prevRow = t.row
    prevStart = t.start
  }
  return data
}
