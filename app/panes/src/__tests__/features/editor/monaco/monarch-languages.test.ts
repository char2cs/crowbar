import { describe, expect, it } from 'vitest'
import { editor, languages } from 'monaco-editor/esm/vs/editor/editor.api.js'
import { registerMonarchLanguages } from '@/features/editor/monaco/monarch-languages'

registerMonarchLanguages()

function tokenTypes(languageId: string, line: string): string[] {
  return editor.tokenize(line, languageId)[0].map((token) => token.type)
}

describe('registerMonarchLanguages', () => {
  it.each([
    'diff',
    'gitignore',
    'gitattributes',
    'toml',
    'zig',
    'elm',
    'elisp',
    'lockfile',
    'ocaml',
  ])('registers the %s language', (languageId) => {
    expect(languages.getLanguages().some((language) => language.id === languageId)).toBe(true)
  })

  it('claims the ignore-file names for gitignore', () => {
    const gitignore = languages.getLanguages().find((language) => language.id === 'gitignore')
    expect(gitignore?.filenames).toContain('.dockerignore')
  })

  it.each([
    ['diff', '+added', 'string'],
    ['diff', '-removed', 'regexp'],
    ['toml', 'name = "x"', 'key'],
    ['zig', 'const x = 1;', 'keyword'],
    ['ocaml', 'let x = 1', 'keyword'],
  ])('tokenizes %s line %j with a %s token', (languageId, line, type) => {
    expect(tokenTypes(languageId, line).some((t) => t.startsWith(type))).toBe(true)
  })

  it('stays idempotent when called again', () => {
    registerMonarchLanguages()
    expect(languages.getLanguages().filter((language) => language.id === 'zig')).toHaveLength(1)
  })
})
