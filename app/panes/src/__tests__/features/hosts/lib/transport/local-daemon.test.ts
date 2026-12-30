import { afterEach, describe, expect, it } from 'vitest'
import { enterShell, leaveShell } from '@/__tests__/__fixtures__/shell/in-shell'
import { hasLocalDaemon } from '@/features/hosts/lib/transport/local-daemon'

afterEach(leaveShell)

describe('hasLocalDaemon', () => {
  it('is true in a browser, whose page the daemon serves', () => {
    expect(hasLocalDaemon()).toBe(true)
  })

  it.each([
    ['this computer’s own Engine', 'local', true],
    ['another computer’s Engine', 'h1', false],
  ])('in a page the shell opened for %s', (_name, host, expected) => {
    enterShell(host)
    expect(hasLocalDaemon()).toBe(expected)
  })
})
