import { afterEach, describe, expect, it, vi } from 'vitest'
import { gitRevision } from './git-revision'

describe('gitRevision', () => {
  afterEach(() => {
    vi.unstubAllEnvs()
  })

  it('answers the short HEAD revision of the checkout', () => {
    expect(gitRevision()).toMatch(/^[0-9a-f]{7,40}$/)
  })

  it('answers dev when git cannot run', () => {
    vi.stubEnv('PATH', '')
    expect(gitRevision()).toBe('dev')
  })
})
