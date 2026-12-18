import { afterEach, describe, expect, it, vi } from 'vitest'

const platform = vi.hoisted(() => ({ IS_MOBILE: false }))
vi.mock('@/lib/bridge/platform', () => platform)

import { hasLocalDaemon } from '@/features/hosts/lib/transport/local-daemon'

describe('hasLocalDaemon', () => {
  afterEach(() => {
    platform.IS_MOBILE = false
  })

  it.each([
    ['on a computer', false, true],
    ['on a phone', true, false],
  ])('is %s: %s -> %s', (_name, isMobile, expected) => {
    platform.IS_MOBILE = isMobile
    expect(hasLocalDaemon()).toBe(expected)
  })
})
