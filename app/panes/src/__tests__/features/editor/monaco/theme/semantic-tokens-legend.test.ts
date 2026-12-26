import { describe, expect, it } from 'vitest'
import {
  SEMANTIC_TOKEN_LEGEND,
  encodeShikiTokens,
} from '@/features/editor/monaco/theme/semantic-tokens-legend'

const TOKEN_TYPES = [
  'namespace',
  'type',
  'class',
  'enum',
  'interface',
  'struct',
  'typeParameter',
  'parameter',
  'variable',
  'property',
  'enumMember',
  'event',
  'function',
  'method',
  'macro',
  'keyword',
  'modifier',
  'comment',
  'string',
  'number',
  'regexp',
  'operator',
  'decorator',
  'label',
  'tag',
  'attribute',
]

const TOKEN_MODIFIERS = [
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
]

const idx = (t: string) => SEMANTIC_TOKEN_LEGEND.tokenTypes.indexOf(t)

describe('semantic token legend', () => {
  it.each([
    ['token types', SEMANTIC_TOKEN_LEGEND.tokenTypes, TOKEN_TYPES],
    ['token modifiers', SEMANTIC_TOKEN_LEGEND.tokenModifiers, TOKEN_MODIFIERS],
  ])('pins the %s wire contract shared with the daemon', (_name, actual, expected) => {
    expect(actual).toEqual(expected)
  })
})

describe('encodeShikiTokens', () => {
  it.each([
    [
      'delta-encodes tokens relative to the previous one',
      [
        { category: 'function', row: 0, start: 4, end: 12 },
        { category: 'function', row: 0, start: 20, end: 23 },
        { category: 'type', row: 2, start: 2, end: 5 },
      ],
      [0, 4, 8, idx('function'), 0, 0, 16, 3, idx('function'), 0, 2, 2, 3, idx('type'), 0],
    ],
    [
      'encodes a constant as a readonly variable',
      [{ category: 'constant', row: 0, start: 0, end: 3 }],
      [0, 0, 3, idx('variable'), 0b1],
    ],
  ] as const)('%s', (_name, tokens, expected) => {
    expect(Array.from(encodeShikiTokens(tokens))).toEqual(expected)
  })
})
