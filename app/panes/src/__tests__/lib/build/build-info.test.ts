import { afterEach, describe, it, expect, vi } from 'vitest'
import { getBuildInfo } from '@/lib/build/build-info'

interface BuildEnv {
  DEV: boolean
  VITE_BUILD_CHANNEL?: string
  VITE_BUILD_VERSION?: string
  VITE_BUILD_TIMESTAMP?: string
}

afterEach(() => vi.unstubAllEnvs())

function resolveBuildInfo(env: BuildEnv) {
  vi.stubEnv('DEV', env.DEV)
  vi.stubEnv('VITE_BUILD_CHANNEL', env.VITE_BUILD_CHANNEL)
  vi.stubEnv('VITE_BUILD_VERSION', env.VITE_BUILD_VERSION)
  vi.stubEnv('VITE_BUILD_TIMESTAMP', env.VITE_BUILD_TIMESTAMP)
  return getBuildInfo()
}

const STAMP = '2026-09-12T03:14:00Z'

const CASES: Array<[string, BuildEnv, object]> = [
  [
    'is dev whenever DEV is true, regardless of any CI channel stamp',
    { DEV: true, VITE_BUILD_CHANNEL: 'release' },
    { channel: 'dev' },
  ],
  [
    'is nightly and carries no version, even if one is stamped',
    {
      DEV: false,
      VITE_BUILD_CHANNEL: 'nightly',
      VITE_BUILD_VERSION: 'v1.2.3',
      VITE_BUILD_TIMESTAMP: STAMP,
    },
    { channel: 'nightly', timestamp: STAMP },
  ],
  [
    'is beta and carries both version and timestamp',
    {
      DEV: false,
      VITE_BUILD_CHANNEL: 'beta',
      VITE_BUILD_VERSION: 'v0.9.2-beta.1',
      VITE_BUILD_TIMESTAMP: STAMP,
    },
    { channel: 'beta', version: 'v0.9.2-beta.1', timestamp: STAMP },
  ],
  [
    'falls back to a quiet release when no CI channel is stamped',
    { DEV: false, VITE_BUILD_VERSION: 'v1.0.0' },
    { channel: 'release', version: 'v1.0.0' },
  ],
  [
    'is release for an explicit release stamp',
    { DEV: false, VITE_BUILD_CHANNEL: 'release', VITE_BUILD_VERSION: 'v1.0.0' },
    { channel: 'release', version: 'v1.0.0' },
  ],
]

describe('getBuildInfo', () => {
  it.each(CASES)('%s', (_name, env, expected) => {
    expect(resolveBuildInfo(env)).toMatchObject(expected)
  })
})
