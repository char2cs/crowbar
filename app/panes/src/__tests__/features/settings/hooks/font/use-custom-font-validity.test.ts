import { renderHook, waitFor } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { useCustomFontValidity } from '@/features/settings/hooks/font/use-custom-font-validity'

const custom = {
  value: 'Berkeley Mono',
  resolvedValue: 'Berkeley Mono',
  primaryValue: 'Berkeley Mono',
}

describe('useCustomFontValidity', () => {
  it('validates a custom font absent from the list', async () => {
    const validate = vi.fn().mockResolvedValue(true)

    const { result } = renderHook(() =>
      useCustomFontValidity({ ...custom, availableFontFamilies: [] }, validate),
    )

    await waitFor(() => expect(result.current).toBe(true))
    expect(validate).toHaveBeenCalledWith('Berkeley Mono')
  })

  it.each([
    ['a font already listed', { availableFontFamilies: ['Berkeley Mono'] }],
    [
      'a value that was resolved to something else',
      { availableFontFamilies: [], resolvedValue: 'Menlo' },
    ],
    ['no primary family', { availableFontFamilies: [], primaryValue: undefined }],
  ])('does not validate %s', (_name, patch) => {
    const validate = vi.fn().mockResolvedValue(true)

    const { result } = renderHook(() => useCustomFontValidity({ ...custom, ...patch }, validate))

    expect(validate).not.toHaveBeenCalled()
    expect(result.current).toBe(false)
  })
})
