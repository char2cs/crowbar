import { act, render, screen } from '@testing-library/react'
import { beforeEach, describe, expect, it } from 'vitest'
import { FileTreeSettings } from '@/features/settings/components/tabs/files/file-tree-settings'
import { getDefaultSettingsSnapshot } from '@/features/settings/config/default-settings'
import { useSettingsStore } from '@/features/settings/stores/settings-store'

beforeEach(() => {
  act(() => useSettingsStore.setState({ settings: getDefaultSettingsSnapshot() }))
})

describe('FileTreeSettings', () => {
  it.each([
    ['Display'],
    ['Filters'],
    ['Indent Size'],
    ['Density'],
    ['Respect .gitignore'],
    ['Hidden Files'],
    ['Hidden Directories'],
  ])('offers %s', (label) => {
    render(<FileTreeSettings />)

    expect(screen.getAllByText(label).length).toBeGreaterThan(0)
  })
})
