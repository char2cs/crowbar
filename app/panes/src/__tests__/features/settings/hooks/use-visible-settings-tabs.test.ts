import { act, renderHook } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import { useVisibleSettingsTabs } from '@/features/settings/hooks/use-visible-settings-tabs'
import { useAgentProvidersStore } from '@/features/settings/stores/agent-providers-store'
import { useSettingsStore } from '@/features/settings/stores/settings-store'
import type { SettingsTabItem } from '@/features/settings/components/nav/settings-tab-item'

const tabs = [
  { id: 'appearance', label: 'Appearance' },
  { id: 'terminal', label: 'Terminal' },
  { id: 'providers', label: 'Agents' },
] as SettingsTabItem[]
const agent = (id: string, displayName: string) => ({ id, displayName }) as AgentProvider

afterEach(() => act(() => useSettingsStore.getState().clearSearch()))

const shown = (hook: { current: SettingsTabItem[] }) => hook.current.map((t) => t.id)

function search(query: string, resultTabs: string[] = []) {
  act(() =>
    useSettingsStore.setState((state) => {
      state.search.query = query
      state.search.results = resultTabs.map((tab) => ({ tab, score: 1 }) as never)
    }),
  )
}

describe('useVisibleSettingsTabs', () => {
  it.each([
    ['every tab without a search', '', [], ['appearance', 'terminal', 'providers']],
    ['only tabs with a search hit', 'cursor', ['terminal'], ['terminal']],
    ['the Agents tab for the name of a listed agent', 'zyx', [], ['providers']],
    ['no tab for an agent that is not listed', 'wvu', [], []],
  ])('shows %s', (_name, query, resultTabs, expected) => {
    act(() => useAgentProvidersStore.getState().setProviders([agent('mine', 'Zyx Coder')]))
    search(query, resultTabs)

    const { result } = renderHook(() => useVisibleSettingsTabs(tabs))

    expect(shown(result)).toEqual(expected)
  })

  it('shows the Agents tab once an agent of that name is listed', () => {
    act(() => useAgentProvidersStore.getState().setProviders([]))
    search('wvu')
    const { result } = renderHook(() => useVisibleSettingsTabs(tabs))
    expect(shown(result)).toEqual([])

    act(() => useAgentProvidersStore.getState().setProviders([agent('later', 'Wvu')]))

    expect(shown(result)).toEqual(['providers'])
  })

  it('reads the list of agents when a search is the first to need it', () => {
    const loadLocal = vi.fn(() => Promise.resolve())
    useAgentProvidersStore.setState({ status: 'idle', providers: [], loadLocal })
    renderHook(() => useVisibleSettingsTabs(tabs))
    expect(loadLocal).not.toHaveBeenCalled()

    search('zyx')

    expect(loadLocal).toHaveBeenCalledOnce()
  })
})
