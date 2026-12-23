export const SHIKI_CATEGORY = {
  function: 'function',
  type: 'type',
  constant: 'constant',
  variable: 'variable',
  property: 'property',
  tag: 'tag',
  attribute: 'attribute',
  keyword: 'keyword',
  string: 'string',
  comment: 'comment',
  number: 'number',
  operator: 'operator',
} as const

const C = SHIKI_CATEGORY

type ShikiCategory = (typeof SHIKI_CATEGORY)[keyof typeof SHIKI_CATEGORY]
type StructuralCategory =
  typeof C.keyword | typeof C.string | typeof C.comment | typeof C.number | typeof C.operator

const COMMENT_SCOPE = 'comment'
const KEYWORD_SCOPE = 'keyword'
const STRING_SCOPE = 'string'

const UNCATEGORISED_SCOPES = [
  'variable.language',
  'comment',
  STRING_SCOPE,
  KEYWORD_SCOPE,
  'storage',
  'constant',
  'punctuation',
  'operator',
  'markup',
  'invalid',
  'meta',
  'source',
  'text',
  'entity',
  'support',
]

function scopeEntries(
  category: ShikiCategory | null,
  scopes: readonly string[],
): [string, ShikiCategory | null][] {
  return scopes.map((scope) => [scope, category])
}

const SCOPE_CATEGORY: Readonly<Record<string, ShikiCategory | null>> = Object.freeze(
  Object.fromEntries<ShikiCategory | null>([
    ...scopeEntries(C.function, [
      'entity.name.function',
      'entity.name.method',
      'support.function',
      'variable.function',
      'meta.function-call.generic',
    ]),
    ...scopeEntries(C.type, [
      'entity.name.type',
      'entity.name.class',
      'entity.name.struct',
      'entity.name.enum',
      'entity.name.interface',
      'entity.name.namespace',
      'entity.other.inherited-class',
      'support.class',
      'support.type',
    ]),
    ...scopeEntries(C.property, [
      'support.type.property-name',
      'variable.other.property',
      'variable.other.member',
      'support.variable.property',
      'meta.object-literal.key',
      'meta.attribute',
    ]),
    ...scopeEntries(C.constant, [
      'variable.other.constant',
      'variable.other.enummember',
      'constant.language',
      'constant.other',
      'support.constant',
    ]),
    ...scopeEntries(C.tag, ['entity.name.tag']),
    ...scopeEntries(C.attribute, ['entity.other.attribute-name']),
    ...scopeEntries(C.variable, ['variable']),
    ...scopeEntries(null, UNCATEGORISED_SCOPES),
  ]),
)

const STRUCTURAL_CATEGORY: Readonly<Record<string, StructuralCategory>> = Object.freeze({
  'keyword.operator': C.operator,
  [KEYWORD_SCOPE]: C.keyword,
  storage: C.keyword,
  [STRING_SCOPE]: C.string,
  'constant.numeric': C.number,
})

function isCommentScope(scope: string): boolean {
  return scope === COMMENT_SCOPE || scope.startsWith(`${COMMENT_SCOPE}.`)
}

const NO_STRUCTURAL_CATEGORY: Readonly<Record<string, StructuralCategory>> = Object.freeze({})

function lookupScope(
  probe: string,
  structuralHits: Readonly<Record<string, StructuralCategory>>,
): ShikiCategory | null | undefined {
  if (Object.hasOwn(structuralHits, probe)) return structuralHits[probe]
  if (Object.hasOwn(SCOPE_CATEGORY, probe)) return SCOPE_CATEGORY[probe]
  const dot = probe.lastIndexOf('.')
  if (dot <= 0) return undefined
  return lookupScope(probe.slice(0, dot), structuralHits)
}

function categoryOf(
  scopes: readonly string[],
  structuralHits: Readonly<Record<string, StructuralCategory>>,
): ShikiCategory | null {
  for (const scope of [...scopes].reverse()) {
    const hit = lookupScope(scope, structuralHits)
    if (hit !== undefined) return hit
  }
  return null
}

export function scopeCategory(scopes: readonly string[]): ShikiCategory | null {
  if (scopes.some(isCommentScope)) return null
  return categoryOf(scopes, NO_STRUCTURAL_CATEGORY)
}

export function structuralScopeCategory(scopes: readonly string[]): ShikiCategory | null {
  if (scopes.some(isCommentScope)) return C.comment
  return categoryOf(scopes, STRUCTURAL_CATEGORY)
}
