import { afterEach, describe, expect, it, vi } from 'vitest'

afterEach(() => {
  vi.unstubAllEnvs()
  vi.resetModules()
})

const defaultsUnder = async (mode: 'dev' | 'prod') => {
  vi.stubEnv('DEV', mode === 'dev')
  vi.resetModules()
  return (await import('@/features/settings/config/default-settings')).defaultSettings
}

describe('default settings', () => {
  it('shows the build readout only in a development build', async () => {
    expect((await defaultsUnder('prod')).buildReadout).toBe(false)
    expect((await defaultsUnder('dev')).buildReadout).toBe(true)
  })
})
