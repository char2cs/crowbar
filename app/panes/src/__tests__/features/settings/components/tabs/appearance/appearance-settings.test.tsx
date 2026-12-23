import { act, cleanup, render } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { AppearanceSettings } from '@/features/settings/components/tabs/appearance/appearance-settings'
import { getDefaultSettingsSnapshot } from '@/features/settings/config/default-settings'
import { useSettingsStore } from '@/features/settings/stores/settings-store'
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
