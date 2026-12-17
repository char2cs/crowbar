import { describe, expect, it } from 'vitest'
import { hasGrammar, toMonacoLanguageId } from '@/features/editor/monaco/language'

describe('toMonacoLanguageId', () => {
  it.each([
    ['bash', 'shell'],
    ['javascriptreact', 'javascript'],
    ['protobuf', 'proto'],
    ['dotenv', 'plaintext'],
    ['unknown-language', 'unknown-language'],
    [null, 'plaintext'],
    [undefined, 'plaintext'],
    ['', 'plaintext'],
    ['constructor', 'constructor'],
  ])('maps %s to %s', (languageId, expected) => {
    expect(toMonacoLanguageId(languageId)).toBe(expected)
  })
})

describe('hasGrammar', () => {
  it.each([
    ['typescript', true],
    ['bash', true],
    ['dotenv', false],
    ['text', false],
    ['unknown-language', false],
    ['constructor', false],
  ])('%s has a grammar: %s', (languageId, expected) => {
    expect(hasGrammar(languageId)).toBe(expected)
  })
})
