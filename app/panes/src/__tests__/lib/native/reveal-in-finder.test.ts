import { afterEach, describe, expect, it, vi } from 'vitest'
import { enterShell, leaveShell } from '@/__tests__/__fixtures__/shell/in-shell'
import { revealItemInFinder } from '@/lib/native/reveal-in-finder'

afterEach(leaveShell)

describe('revealItemInFinder', () => {
  it('asks the shell to show the file', () => {
    const post = vi.spyOn(enterShell(), 'post')

    revealItemInFinder('/tmp/a')

    expect(post.mock.calls.map(([frame]) => JSON.parse(frame))).toEqual([
      { sdk: 1, kind: 'shell.reveal', path: '/tmp/a' },
    ])
  })
})
