import { describe, expect, it } from 'vitest'
import { revealOf, revealParams } from '@/review/session/reveal-params'

const PANE_VALUE = /^[A-Za-z0-9\-_:.]{1,128}$/

describe('reveal params', () => {
  it.each([
    'README.md',
    'src/new/a.py',
    'with space é "q" 🎉.txt',
    `${'deep/'.repeat(60)}file?.ts`,
  ])('carry %s through values a pane accepts', (path) => {
    const params = revealParams(path, 7)

    Object.values(params).forEach((value) => expect(value).toMatch(PANE_VALUE))
    expect(revealOf({ threadId: 't1', ...params })).toEqual({ path, nonce: 7 })
  })

  it('differ for the same file when it is asked for again, so that the shell passes them on', () => {
    expect(revealParams('a.ts', 1)).not.toEqual(revealParams('a.ts', 2))
  })

  it.each([
    ['without a file', 'threadId', undefined],
    ['before wishes had a time', 'file', { path: 'a', nonce: 0 }],
  ])('tell what a pane opened %s shows', (_, key, reveal) => {
    expect(revealOf({ [key]: 'YQ' })).toEqual(reveal)
  })
})
