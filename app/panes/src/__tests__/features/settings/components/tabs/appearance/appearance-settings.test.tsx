import { act, cleanup, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { AppearanceSettings } from '@/features/settings/components/tabs/appearance/appearance-settings'
import { getDefaultSettingsSnapshot } from '@/features/settings/config/default-settings'
import { useSettingsStore } from '@/features/settings/stores/settings-store'
import { SettingsSearchIndexCache } from '@/features/settings/lib/search/settings-search-index-cache'
import { themeRegistry } from '@/extensions/theme-registry'

function colorThemeTriggerValue(): string {
  const trigger = document.querySelectorAll('[data-slot="select-trigger"]')[0]
  const label = trigger?.textContent?.trim() ?? ''
  return themeRegistry.getAllThemes().find((theme) => theme.name === label)?.id ?? label
}

describe('AppearanceSettings color theme picker', () => {
  beforeEach(() => {
    act(() => {
      useSettingsStore.setState({ settings: getDefaultSettingsSnapshot() })
    })
  })

  afterEach(() => {
    cleanup()
  })

  it('never displays a theme that is absent from its own menu', async () => {
    await act(async () => {
      await useSettingsStore.getState().updateSetting('theme', 'terra')
    })

    render(<AppearanceSettings />)

    const shown = colorThemeTriggerValue()
    expect(shown).not.toBe('terra')
    expect(
      themeRegistry.getTheme(shown),
      `Color Theme shows "${shown}", which is in no menu option`,
    ).toBeTruthy()
  })

  it('leaves a live theme selected', async () => {
    await act(async () => {
      await useSettingsStore.getState().updateSetting('theme', 'frosted')
    })

    render(<AppearanceSettings />)

    expect(colorThemeTriggerValue()).toBe('frosted')
  })
})

describe('AppearanceSettings layout on the phone shell', () => {
  it.each(['Sidebar Position', 'Tab list', 'Sidebar follows focus'])(
    'neither draws nor finds %s, which has no sidebar or tab strip to act on',
    async (label) => {
      render(<AppearanceSettings />)
      const records = await new SettingsSearchIndexCache().load()

      expect(screen.queryByText(label)).toBeNull()
      expect(records.map((record) => record.label)).not.toContain(label)
    },
  )
})
