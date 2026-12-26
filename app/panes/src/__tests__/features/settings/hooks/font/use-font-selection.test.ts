import { renderHook } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { useFontSelection } from '@/features/settings/hooks/font/use-font-selection'

describe('useFontSelection', () => {
  it('offers only monospace fonts for a monospace picker', () => {
    const { result } = renderHook(() =>
      useFontSelection('Geist Mono Variable', { monospaceOnly: true }),
    )

    expect(result.current.fontOptions.length).toBeGreaterThan(0)
    expect(result.current.fontOptions.map((o) => o.value)).toContain('Geist Mono Variable')
    expect(result.current.fontOptions.map((o) => o.value)).not.toContain('Geist Variable')
  })

  it('resolves an unavailable font to the default', () => {
    const { result } = renderHook(() => useFontSelection('', { monospaceOnly: false }))

    expect(result.current.resolvedValue).not.toBe('')
  })
})
