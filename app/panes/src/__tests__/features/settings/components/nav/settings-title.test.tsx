import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { SettingsTitle } from '@/features/settings/components/nav/settings-title'
import type { SettingsTabItem } from '@/features/settings/components/nav/settings-tab-item'

const Icon = () => <svg />
const tabs: SettingsTabItem[] = [
  { id: 'appearance', label: 'Appearance', icon: Icon },
  { id: 'terminal', label: 'Terminal', icon: Icon },
]

describe('SettingsTitle', () => {
  it('names the active tab in the compact switcher', () => {
    render(<SettingsTitle tabs={tabs} activeTab="terminal" onTabChange={vi.fn()} />)

    expect(screen.getByText('Settings')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: /Terminal/ })).toBeInTheDocument()
  })

  it('switches tab from the menu', async () => {
    const onTabChange = vi.fn()
    render(<SettingsTitle tabs={tabs} activeTab="terminal" onTabChange={onTabChange} />)

    await userEvent.click(screen.getByRole('button', { name: /Terminal/ }))
    await userEvent.click(await screen.findByRole('menuitem', { name: 'Appearance' }))

    expect(onTabChange).toHaveBeenCalledWith('appearance')
  })
})
