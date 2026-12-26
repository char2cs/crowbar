import { act, render, screen } from '@testing-library/react'
import { beforeEach, describe, expect, it } from 'vitest'
import { UiFontSizeRow } from '@/features/settings/components/tabs/appearance/ui-font-size-row'
import { getDefaultSettingsSnapshot } from '@/features/settings/config/default-settings'
import { useSettingsStore } from '@/features/settings/stores/settings-store'

beforeEach(() => {
  act(() => useSettingsStore.setState({ settings: getDefaultSettingsSnapshot() }))
})

describe('UiFontSizeRow', () => {
  it('labels the control with the formatted size', () => {
    act(() =>
      useSettingsStore.setState({ settings: { ...getDefaultSettingsSnapshot(), uiFontSize: 15 } }),
    )

    render(<UiFontSizeRow />)

    expect(screen.getByLabelText('UI font size: 15.00 pixels')).toBeInTheDocument()
  })
})
