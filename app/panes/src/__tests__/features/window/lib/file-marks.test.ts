import { describe, expect, it } from 'vitest'
import { fileMarks } from '@/features/window/lib/file-marks'

const badge = (owner: string, data: { text?: string; tone: string }) => ({
  owner,
  surface: 'row.badges',
  kind: 'badge' as const,
  data,
})
const marked = (owner: string, letter: string) => badge(owner, { text: letter, tone: 'warning' })
const ignored = badge('git', { tone: 'muted' })
const git = (letter: string) => ({ git: { letter, tone: 'warning' } })

type Table = Record<string, ReturnType<typeof badge>[]>

const markOf = (table: Table, path: string, owners = ['git', 'lint']) =>
  fileMarks(table, { root: '/r', owners })(path)

describe('fileMarks', () => {
  it.each([
    [
      'its own badge',
      { '/r/build': [ignored], '/r/build/a': [marked('git', 'M')] },
      'build/a',
      git('M'),
    ],
    ['an ignored directory', { '/r/build': [ignored] }, 'build/out/a.o', { ignored: true }],
    ['a directory reported whole', { '/r/docs': [marked('git', 'U')] }, 'docs/g/a.md', git('U')],
    [
      'the nearest whole directory',
      { '/r/docs': [marked('git', 'U')], '/r/docs/g': [marked('git', 'A')] },
      'docs/g/a.md',
      git('A'),
    ],
    [
      'no roll-up with a marked child beneath',
      { '/r/src': [marked('git', 'M')], '/r/src/main': [marked('git', 'M')] },
      'src/other',
      {},
    ],
    ['no sibling', { '/r/docs': [marked('git', 'U')] }, 'docs2/a', {}],
    ['no file outside the root', { '/other/a': [marked('git', 'M')] }, 'a', {}],
    ['a relative target', { a: [marked('git', 'M')] }, 'a', git('M')],
  ] as [string, Table, string, object][])('draws %s', (_name, table, path, expected) => {
    expect(markOf(table, path)).toEqual(expected)
  })

  it('takes the letter of the first owner in contributions order', () => {
    const table = { '/r/a': [marked('git', 'A')], '/r': [marked('lint', '3')] }
    const both = { '/r/a': [marked('lint', '3'), marked('git', 'A')] }
    expect(markOf(table, 'a')).toEqual(git('A'))
    expect(markOf(both, 'a')).toEqual(git('A'))
    expect(markOf(both, 'a', ['lint', 'git'])).toEqual(git('3'))
  })

  it('draws nothing without badges', () => {
    expect(fileMarks(undefined, { root: '/r', owners: [] })('a')).toEqual({})
  })
})
