import { render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { SettingsPanels } from '@/features/settings/components/dialog/settings-panels'
import type { SettingsTabItem } from '@/features/settings/components/nav/settings-tab-item'

const Icon = () => <svg />
const tabs: SettingsTabItem[] = [
  { id: 'appearance', label: 'Appearance', icon: Icon },
  { id: 'terminal', label: 'Terminal', icon: Icon },
]

describe('SettingsPanels', () => {
  it('labels the content panel by the active tab and renders its children', () => {
    render(
      <SettingsPanels tabs={tabs} activeTab="terminal" onTabChange={vi.fn()}>
        <p>terminal content</p>
      </SettingsPanels>,
    )

    const panel = screen.getByRole('tabpanel')
    expect(panel).toHaveAttribute('id', 'settings-panel-terminal')
    expect(panel).toHaveAttribute('aria-labelledby', 'settings-tab-terminal')
    expect(panel).toHaveTextContent('terminal content')
  })

  it('lists every tab in the rail', () => {
    render(
      <SettingsPanels tabs={tabs} activeTab="terminal" onTabChange={vi.fn()}>
        <p />
      </SettingsPanels>,
    )

    expect(screen.getAllByRole('tab')).toHaveLength(2)
  })
})
