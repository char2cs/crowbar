import { act, cleanup, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { MarkdownFontSizeRow } from '@/features/settings/components/tabs/editor/markdown-font-size-row'
import { getDefaultSettingsSnapshot } from '@/features/settings/config/default-settings'
import { useSettingsStore } from '@/features/settings/stores/settings-store'

beforeEach(() => {
  act(() => useSettingsStore.setState({ settings: getDefaultSettingsSnapshot() }))
})

afterEach(cleanup)

describe('MarkdownFontSizeRow', () => {
  it('names the input after the current size', () => {
    const size = getDefaultSettingsSnapshot().markdownFontSize
    render(<MarkdownFontSizeRow />)
    expect(
      screen.getByRole('textbox', { name: `Markdown font size: ${size} pixels` }),
    ).toBeInTheDocument()
  })
})
