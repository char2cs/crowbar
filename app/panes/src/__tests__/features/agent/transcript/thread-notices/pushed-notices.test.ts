import { describe, expect, it } from 'vitest'
import { actionKey, pushedNotices } from '@/features/agent/transcript/thread-notices/pushed-notices'

const notice = { text: 'Making a branch failed', tone: 'negative' }
const held = (surface: string, kind: 'notice' | 'badge', data: unknown) => ({
  owner: 'git',
  surface,
  kind,
  data,
})

describe('pushedNotices', () => {
  it.each([
    [
      'a notice on the thread’s notices',
      held('thread.notices', 'notice', notice),
      [{ ...notice, extensionId: 'git' }],
    ],
    ['a notice on another surface', held('row.subtitle', 'notice', notice), []],
    ['another kind on that surface', held('thread.notices', 'badge', notice), []],
    ['a notice with no words', held('thread.notices', 'notice', { tone: 'muted' }), []],
    ['a notice with no data', held('thread.notices', 'notice', null), []],
  ])('reads %s', (_name, decoration, expected) => {
    expect(pushedNotices([decoration])).toEqual(expected)
  })

  it('reads nothing where nothing was pushed', () => {
    expect(pushedNotices(undefined)).toEqual([])
  })

  it('tells two actions apart by their params', () => {
    const on = (branch: string) => actionKey('git', 'git.retry', { branch })

    expect(on('a')).not.toBe(on('b'))
    expect(on('a')).toBe(on('a'))
  })
})
