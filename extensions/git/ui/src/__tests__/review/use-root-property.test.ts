import { act, renderHook, waitFor } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'
import { useRootProperty } from '@/review/use-root-property'

afterEach(() => {
  document.documentElement.style.removeProperty('--app-ui-scale')
})

describe('useRootProperty', () => {
  it('follows what the host publishes', async () => {
    const { result } = renderHook(() => useRootProperty('--app-ui-scale'))
    expect(result.current).toBe('')

    act(() => document.documentElement.style.setProperty('--app-ui-scale', ' 1.5'))

    await waitFor(() => expect(result.current).toBe('1.5'))
  })
})
