import { act, renderHook } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { useThemeOptions } from '@/features/settings/hooks/field/use-theme-options'

const crowbar = { id: 'crowbar', name: 'Crowbar' }
const frosted = { id: 'frosted', name: 'Frosted' }

class FakeRegistry {
  private callback: () => void = () => {}

  constructor(private readonly themes: (typeof crowbar)[]) {}

  getAllThemes = () => this.themes
  getTheme = (id: string) => [crowbar, frosted].find((t) => t.id === id)
  onRegistryChange = (callback: () => void) => {
    this.callback = callback
    return () => {}
  }
  notify = () => this.callback()
}

const registryOf = (themes: (typeof crowbar)[]) => {
  const registry = new FakeRegistry(themes)
  return { registry, notify: registry.notify }
}

describe('useThemeOptions', () => {
  it.each([
    ['lists every registered theme', [crowbar, frosted], 'crowbar', ['crowbar', 'frosted']],
    ['puts an unlisted selected theme first', [crowbar], 'frosted', ['frosted', 'crowbar']],
    ['ignores an unknown selection', [crowbar], 'ghost', ['crowbar']],
  ])('%s', (_name, themes, selected, expected) => {
    const { registry } = registryOf(themes)

    const { result } = renderHook(() => useThemeOptions(registry, selected))

    expect(result.current.map((o) => o.value)).toEqual(expected)
  })

  it('reloads when the registry changes', () => {
    const themes = [crowbar]
    const { registry, notify } = registryOf(themes)
    const { result } = renderHook(() => useThemeOptions(registry, 'crowbar'))

    themes.push(frosted)
    act(() => notify())

    expect(result.current).toHaveLength(2)
  })
})
