import { act, render, screen, waitFor } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'
import SettingsSection from '@/features/settings/components/form/settings-section'
import { SettingRow } from '@/features/settings/components/form/setting-row'
import { useSettingsStore } from '@/features/settings/stores/settings-store'

const AppearanceLikePanel = () => (
  <div>
    <SettingsSection title="Theme">
      <SettingRow label="Color Theme" description="Choose your active color theme">
        <button type="button">theme-control</button>
      </SettingRow>
    </SettingsSection>
    <SettingsSection title="Icons">
      <SettingRow label="Icon Theme" description="Icons displayed in the file tree and tabs">
        <button type="button">icon-control</button>
      </SettingRow>
    </SettingsSection>
    <SettingsSection title="Typography">
      <SettingRow label="UI Font Family" description="Font family for UI elements">
        <button type="button">font-family-control</button>
      </SettingRow>
      <SettingRow label="UI Font Size" description="Adjust UI text and icon scale">
        <button type="button">font-size-control</button>
      </SettingRow>
    </SettingsSection>
    <SettingsSection title="Layout">
      <SettingRow label="Sidebar Position" description="Which side the file sidebar appears on">
        <button type="button">sidebar-control</button>
      </SettingRow>
    </SettingsSection>
  </div>
)

const setQuery = (query: string) => {
  act(() => {
    useSettingsStore.getState().setSearchQuery(query)
  })
}

afterEach(() => {
  act(() => {
    useSettingsStore.getState().clearSearch()
  })
})

describe('settings search row filtering', () => {
  it('renders all rows and section headings when the query is empty', () => {
    render(<AppearanceLikePanel />)

    expect(screen.getByText('Color Theme')).toBeInTheDocument()
    expect(screen.getByText('Icon Theme')).toBeInTheDocument()
    expect(screen.getByText('UI Font Family')).toBeInTheDocument()
    expect(screen.getByText('UI Font Size')).toBeInTheDocument()
    expect(screen.getByText('Sidebar Position')).toBeInTheDocument()
    expect(screen.getByText('Typography')).toBeVisible()
  })

  it.each([
    ['font', ['UI Font Family', 'UI Font Size'], ['Color Theme', 'Icon Theme', 'Sidebar Position']],
    ['SIDEBAR APPEARS', ['Sidebar Position'], ['UI Font Family', 'Color Theme']],
  ])('searching "%s" keeps only the matching rows', (query, kept, dropped) => {
    render(<AppearanceLikePanel />)

    setQuery(query)

    kept.forEach((label) => expect(screen.getByText(label)).toBeInTheDocument())
    dropped.forEach((label) => expect(screen.queryByText(label)).not.toBeInTheDocument())
  })

  it('hides the headings of sections the search emptied', () => {
    render(<AppearanceLikePanel />)

    setQuery('font')

    expect(screen.getByText('Typography')).toBeVisible()
    expect(screen.getByText('Theme')).not.toBeVisible()
    expect(screen.getByText('Icons')).not.toBeVisible()
    expect(screen.getByText('Layout')).not.toBeVisible()
  })

  it('clearing the query restores all rows and headings', () => {
    render(<AppearanceLikePanel />)

    setQuery('font')
    expect(screen.queryByText('Color Theme')).not.toBeInTheDocument()

    setQuery('')

    expect(screen.getByText('Color Theme')).toBeInTheDocument()
    expect(screen.getByText('Icon Theme')).toBeInTheDocument()
    expect(screen.getByText('UI Font Family')).toBeInTheDocument()
    expect(screen.getByText('Sidebar Position')).toBeInTheDocument()
    expect(screen.getByText('Theme')).toBeVisible()
    expect(screen.getByText('Icons')).toBeVisible()
    expect(screen.getByText('Layout')).toBeVisible()
  })

  it('fills the search results once the lazily loaded index lands', async () => {
    setQuery('font')

    await waitFor(() =>
      expect(useSettingsStore.getState().search.results.length).toBeGreaterThan(0),
    )
    expect(useSettingsStore.getState().search.isSearching).toBe(false)
  })
})
