import { describe, expect, it, vi } from 'vitest'
import { getDefaultSettingsSnapshot } from '@/features/settings/config/default-settings'
import { SettingsInitialization } from '@/features/settings/lib/storage/settings-initialization'

describe('SettingsInitialization', () => {
  it('runs the initializer once and shares its result', async () => {
    const settings = getDefaultSettingsSnapshot()
    const initialize = vi.fn().mockResolvedValue(settings)
    const initialization = new SettingsInitialization()

    const first = await initialization.run(initialize)
    const second = await initialization.run(initialize)

    expect(initialize).toHaveBeenCalledTimes(1)
    expect(second).toBe(first)
  })
})
