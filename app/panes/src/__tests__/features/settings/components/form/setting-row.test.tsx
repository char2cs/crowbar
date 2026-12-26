import { act, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
const platform = vi.hoisted(() => ({ mobile: false }))
vi.mock('@/lib/shell/platform', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/lib/shell/platform')>()),
  get IS_MOBILE() {
    return platform.mobile
  },
}))

import NumberInput from '@/components/ui/input/number-input'
import SettingsSection from '@/features/settings/components/form/settings-section'
import { SettingRow } from '@/features/settings/components/form/setting-row'
import { useSettingsStore } from '@/features/settings/stores/settings-store'

afterEach(() => {
  platform.mobile = false
  act(() => {
    useSettingsStore.getState().clearSearch()
  })
})

describe('mobile setting rows', () => {
  const rowOf = (label: string) => screen.getByText(label).closest('[data-setting-layout]')

  it('puts the label, its description and the control in one row, inside a card', () => {
    platform.mobile = true
    render(
      <SettingsSection title="Cursor">
        <SettingRow label="Blink" description="Whether the cursor blinks">
          <button type="button">blink-control</button>
        </SettingRow>
      </SettingsSection>,
    )
    const row = rowOf('Blink')
    expect(row).toHaveAttribute('data-setting-layout', 'inline')
    expect(row).toContainElement(screen.getByText('Whether the cursor blinks'))
    expect(row).toContainElement(screen.getByText('blink-control'))
    expect(row?.closest('[data-settings-card]')).not.toBeNull()
  })

  it('wraps a stepper in the number-input slot its row sizes', () => {
    platform.mobile = true
    render(
      <SettingsSection title="Terminal">
        <SettingRow label="Scrollback">
          <NumberInput value={10000} onChange={vi.fn()} />
        </SettingRow>
      </SettingsSection>,
    )
    const control = rowOf('Scrollback')?.querySelector('[data-slot="number-input"]')
    expect(control).not.toBeNull()
    expect(control?.querySelector('input')).toHaveValue('10000')
  })

  it('stacks a control that cannot sit beside its label, with the same row chrome', () => {
    platform.mobile = true
    render(
      <SettingsSection title="Typography">
        <SettingRow label="Font" layout="stacked">
          <button type="button">font-control</button>
        </SettingRow>
      </SettingsSection>,
    )
    expect(rowOf('Font')).toHaveAttribute('data-setting-layout', 'stacked')
    expect(rowOf('Font')?.closest('[data-settings-card]')).not.toBeNull()
  })

  it('leaves the desktop rows and sections as they were', () => {
    render(
      <SettingsSection title="Cursor">
        <SettingRow label="Blink" layout="stacked">
          <button type="button">blink-control</button>
        </SettingRow>
      </SettingsSection>,
    )
    expect(document.querySelector('[data-setting-layout]')).toBeNull()
    expect(document.querySelector('[data-settings-card]')).toBeNull()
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
