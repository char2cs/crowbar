import { renderHook } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { useEffectiveChordMap } from '@/features/keymaps/hooks/use-effective-keymap'
import { TAB_NEW } from '@/features/keymaps/registry'
import { useKeymapStore } from '@/features/keymaps/stores/store'

describe('useEffectiveChordMap', () => {
  it('reflects a user override once it is set', () => {
    const { result } = renderHook(() => useEffectiveChordMap())
    expect(result.current[TAB_NEW]).toBe('mod+t')
    useKeymapStore.getState().actions.setOverride(TAB_NEW, 'mod+y')
    const next = renderHook(() => useEffectiveChordMap())
    expect(next.result.current[TAB_NEW]).toBe('mod+y')
    useKeymapStore.getState().actions.resetOverrides()
  })
})
