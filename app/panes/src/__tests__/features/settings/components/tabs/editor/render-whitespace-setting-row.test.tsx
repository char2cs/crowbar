import { act, cleanup, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { RenderWhitespaceSettingRow } from '@/features/settings/components/tabs/editor/render-whitespace-setting-row'
import { getDefaultSettingsSnapshot } from '@/features/settings/config/default-settings'
import { useSettingsStore } from '@/features/settings/stores/settings-store'

beforeEach(() => {
  act(() =>
    useSettingsStore.setState({
      settings: { ...getDefaultSettingsSnapshot(), renderWhitespace: 'trailing' },
    }),
  )
})

afterEach(cleanup)

describe('RenderWhitespaceSettingRow', () => {
  it('shows the stored whitespace mode', () => {
    render(<RenderWhitespaceSettingRow />)
    expect(screen.getByText('Trailing')).toBeInTheDocument()
  })
})
