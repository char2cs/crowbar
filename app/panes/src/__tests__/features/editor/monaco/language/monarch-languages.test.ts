import { editor, languages } from 'monaco-editor/esm/vs/editor/editor.api.js'
import { describe, expect, it } from 'vitest'
import { registerMonarchLanguages } from '@/features/editor/monaco/language/monarch-languages'

const MONARCH_IDS = [
  'diff',
  'gitignore',
  'gitattributes',
  'toml',
  'zig',
  'elm',
  'elisp',
  'lockfile',
  'ocaml',
]

const registered = () => languages.getLanguages().filter((l) => MONARCH_IDS.includes(l.id))

describe('registerMonarchLanguages', () => {
  it('registers each grammar language once, however often it is called', () => {
    registerMonarchLanguages()
    registerMonarchLanguages()
    expect(
      registered()
        .map((l) => l.id)
        .sort(),
    ).toEqual([...MONARCH_IDS].sort())
  })

  it('maps the ignore file names to the gitignore language', () => {
    const gitignore = languages.getLanguages().find((l) => l.id === 'gitignore')
    expect(gitignore?.filenames).toEqual(expect.arrayContaining(['.gitignore', '.npmignore']))
  })

  it.each([
    ['diff', '+added', 'string.diff'],
    ['diff', '-removed', 'regexp.diff'],
    ['diff', '@@ -1 +1 @@', 'keyword.diff'],
    ['gitignore', '# note', 'comment.gitignore'],
    ['gitignore', '!keep', 'keyword.gitignore'],
    ['toml', '[package]', 'type.toml'],
    ['toml', 'name = "x"', 'key.toml'],
    ['toml', 'on = true', 'keyword.toml'],
    ['zig', '// note', 'comment.zig'],
    ['zig', 'const', 'keyword.zig'],
    ['gitattributes', '# note', 'comment.gitattributes'],
  ])('tokenizes %s line %j starting with %s', (language, line, type) => {
    const [tokens] = editor.tokenize(line, language)
    expect(tokens?.map((t) => t.type)).toContain(type)
  })
})
