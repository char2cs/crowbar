import { act, renderHook } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { useTerminalSearch } from '@/features/terminal/hooks/search/use-terminal-search'
import type { TerminalAddons } from '@/features/terminal/hooks/addon/terminal-addons'

const OPTIONS = { caseSensitive: false, wholeWord: false, regex: false }

afterEach(() => {
  document.documentElement.style.removeProperty('--primary')
})

describe('useTerminalSearch', () => {
  it.each([{ color: '#606c38' }, { color: '#bc4749' }])(
    'fills matches with the theme primary $color, not a fixed blue',
    ({ color }) => {
      document.documentElement.style.setProperty('--primary', color)
      const findNext = vi.fn(() => true)
      const addons = {
        searchAddon: { findNext, onDidChangeResults: () => ({ dispose: () => {} }) },
      } as unknown as TerminalAddons
      const { result } = renderHook(() => useTerminalSearch(null, addons))

      act(() => result.current.barProps.onSearch('needle', OPTIONS))

      const call = findNext.mock.calls[0] as unknown as [
        string,
        { decorations: { matchBackground: string } },
      ]
      expect(call[1].decorations.matchBackground).toBe(color)
    },
  )
})
