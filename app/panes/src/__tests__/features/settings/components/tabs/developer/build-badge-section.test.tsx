import { act, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it } from 'vitest'
import { BuildBadgeSection } from '@/features/settings/components/tabs/developer/build-badge-section'
import { getDefaultSettingsSnapshot } from '@/features/settings/config/default-settings'
import { useSettingsStore } from '@/features/settings/stores/settings-store'

const mode = () => useSettingsStore.getState().settings.buildBadgeOverride
const withMode = (buildBadgeOverride: 'auto' | 'dev' | 'nightly' | 'beta' | 'release' | 'off') =>
  act(() =>
    useSettingsStore.setState({
      settings: { ...getDefaultSettingsSnapshot(), buildBadgeOverride },
    }),
  )

beforeEach(() => withMode('auto'))

describe('BuildBadgeSection', () => {
  it.each([
    ['auto', 'dev'],
    ['release', 'off'],
    ['off', 'auto'],
  ] as const)('cycling from %s lands on %s', async (from, to) => {
    withMode(from)
    render(<BuildBadgeSection />)

    await userEvent.click(screen.getByRole('button', { name: 'Cycle build badge mode' }))

    expect(mode()).toBe(to)
  })

  it('writes the mode picked from the list', async () => {
    render(<BuildBadgeSection />)

    await userEvent.click(screen.getByRole('combobox'))
    await userEvent.click(await screen.findByRole('option', { name: 'Force: Beta' }))

    expect(mode()).toBe('beta')
  })
})
