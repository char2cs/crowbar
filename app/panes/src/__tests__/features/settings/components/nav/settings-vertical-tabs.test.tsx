import { act, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { SettingsVerticalTabs } from '@/features/settings/components/nav/settings-vertical-tabs'
import type { SettingsTabItem } from '@/features/settings/components/nav/settings-tab-item'
import { useSettingsStore } from '@/features/settings/stores/settings-store'

const Icon = () => <svg />
const tabs: SettingsTabItem[] = [
  { id: 'appearance', label: 'Appearance', icon: Icon },
  { id: 'editor', label: 'Editor', icon: Icon },
  { id: 'terminal', label: 'Terminal', icon: Icon },
]

afterEach(() => act(() => useSettingsStore.getState().clearSearch()))

describe('SettingsVerticalTabs', () => {
  it('marks only the active tab as selected', () => {
    render(<SettingsVerticalTabs tabs={tabs} activeTab="editor" onTabChange={vi.fn()} />)

    expect(screen.getByRole('tab', { name: 'Editor' })).toHaveAttribute('aria-selected', 'true')
    expect(screen.getByRole('tab', { name: 'Terminal' })).toHaveAttribute('aria-selected', 'false')
  })

  it('selects a tab on click', async () => {
    const onTabChange = vi.fn()
    render(<SettingsVerticalTabs tabs={tabs} activeTab="editor" onTabChange={onTabChange} />)

    await userEvent.click(screen.getByRole('tab', { name: 'Terminal' }))

    expect(onTabChange).toHaveBeenCalledWith('terminal')
  })

  it.each([
    ['ArrowDown', 'terminal'],
    ['ArrowUp', 'appearance'],
    ['Home', 'appearance'],
    ['End', 'terminal'],
  ])('%s moves to %s from the middle tab', async (key, expected) => {
    const onTabChange = vi.fn()
    render(<SettingsVerticalTabs tabs={tabs} activeTab="editor" onTabChange={onTabChange} />)
    screen.getByRole('tab', { name: 'Editor' }).focus()

    await userEvent.keyboard(`{${key}}`)

    expect(onTabChange).toHaveBeenCalledWith(expected)
  })

  it('says so when a search leaves no tab', () => {
    act(() =>
      useSettingsStore.setState((state) => {
        state.search.query = 'zzz'
        state.search.results = []
      }),
    )

    render(<SettingsVerticalTabs tabs={tabs} activeTab="editor" onTabChange={vi.fn()} />)

    expect(screen.getByText('No matching settings')).toBeInTheDocument()
  })
})
