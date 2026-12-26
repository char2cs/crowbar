import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, it, expect, beforeEach, vi } from 'vitest'

let buildBadgeOverride = 'auto'
const updateSetting = vi.fn()
vi.mock('@/features/settings/stores/settings-store', () => ({
  useSettingsStore: (sel: (s: unknown) => unknown) =>
    sel({ settings: { buildBadgeOverride }, search: { query: '' }, updateSetting }),
  getDefaultSetting: (key: string) => (key === 'buildBadgeOverride' ? 'auto' : undefined),
}))

import { DeveloperSettings } from '@/features/settings/components/tabs/developer/developer-settings'

beforeEach(() => {
  updateSetting.mockClear()
})

describe('DeveloperSettings build badge cycle button', () => {
  it.each([
    ['advances auto to dev', 'auto', 'dev'],
    ['advances release to off', 'release', 'off'],
    ['wraps from the last mode (off) back to auto', 'off', 'auto'],
  ])('%s', async (_name, current, next) => {
    buildBadgeOverride = current
    render(<DeveloperSettings />)
    await userEvent.click(screen.getByRole('button', { name: /cycle build badge mode/i }))
    expect(updateSetting).toHaveBeenCalledWith('buildBadgeOverride', next)
  })
})
