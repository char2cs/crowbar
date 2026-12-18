import { describe, expect, it } from 'vitest'
import { hasGrammar, toMonacoLanguageId } from '@/features/editor/monaco/language/language'

describe('toMonacoLanguageId', () => {
  it.each([
    [null, 'plaintext'],
    [undefined, 'plaintext'],
    ['', 'plaintext'],
    ['bash', 'shell'],
    ['typescriptreact', 'typescript'],
    ['jsonc', 'json'],
    ['nix', 'plaintext'],
    ['cobol', 'cobol'],
    ['toString', 'toString'],
  ])('maps %s to %s', (id, expected) => {
    expect(toMonacoLanguageId(id)).toBe(expected)
  })
})

describe('hasGrammar', () => {
  it.each([
    ['typescript', true],
    ['bash', true],
    ['nix', false],
    ['text', false],
    ['cobol', false],
    ['constructor', false],
  ])('%s gives %s', (id, expected) => {
    expect(hasGrammar(id)).toBe(expected)
  })
})
