import { act, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { SettingRow } from '@/features/settings/components/form/setting-row'
import { useSettingsStore } from '@/features/settings/stores/settings-store'

afterEach(() => {
  act(() => {
    useSettingsStore.getState().clearSearch()
  })
})

describe('setting row activation', () => {
  it('clicking the empty part of the row activates its control', async () => {
    const onClick = vi.fn()
    render(
      <SettingRow label="Blink">
        <button type="button" onClick={onClick}>
          blink-control
        </button>
      </SettingRow>,
    )

    await userEvent.click(screen.getByRole('presentation'))

    expect(onClick).toHaveBeenCalledTimes(1)
  })

  it('labels the control by the row label', () => {
    render(
      <SettingRow label="Blink" description="Whether it blinks">
        <button type="button">blink-control</button>
      </SettingRow>,
    )

    expect(screen.getByRole('button', { name: 'Blink' })).toHaveAccessibleDescription(
      'Whether it blinks',
    )
  })

  it.each([
    ['enabled', true, false],
    ['disabled', false, true],
  ])('shows an %s reset control', async (_label, canReset, disabled) => {
    const onReset = vi.fn()
    render(
      <SettingRow label="Blink" onReset={onReset} canReset={canReset}>
        <button type="button">blink-control</button>
      </SettingRow>,
    )

    const reset = screen.getByRole('button', { name: 'Reset Blink', hidden: true })
    expect(reset).toHaveProperty('disabled', disabled)
  })
})
