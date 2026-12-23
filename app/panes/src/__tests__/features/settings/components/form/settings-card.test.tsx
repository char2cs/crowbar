import { render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

const platform = vi.hoisted(() => ({ mobile: false }))
vi.mock('@/lib/shell/platform', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/lib/shell/platform')>()),
  get IS_MOBILE() {
    return platform.mobile
  },
}))

import { SettingsCard } from '@/features/settings/components/form/settings-card'

afterEach(() => {
  platform.mobile = false
})

describe('SettingsCard', () => {
  it.each([
    ['mobile', true],
    ['desktop', false],
  ])('marks the card chrome only on %s', (_label, mobile) => {
    platform.mobile = mobile
    render(<SettingsCard>content</SettingsCard>)

    const card = screen.getByText('content')
    expect(card.hasAttribute('data-settings-card')).toBe(mobile)
  })
})
