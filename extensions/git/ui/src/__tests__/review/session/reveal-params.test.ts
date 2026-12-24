import { describe, expect, it } from 'vitest'
import { revealedPath, revealParams } from '@/review/session/reveal-params'

const PANE_VALUE = /^[A-Za-z0-9\-_:.]{1,128}$/

describe('reveal params', () => {
  it.each([
    'README.md',
    'src/new/a.py',
    'with space é "q" 🎉.txt',
    `${'deep/'.repeat(60)}file?.ts`,
  ])('carry %s through values a pane accepts', (path) => {
    const params = revealParams(path)

    Object.values(params).forEach((value) => expect(value).toMatch(PANE_VALUE))
    expect(revealedPath({ threadId: 't1', ...params })).toBe(path)
  })

  it('reveal nothing when a pane was opened without a file', () => {
    expect(revealedPath({ threadId: 't1' })).toBeUndefined()
  })
})
