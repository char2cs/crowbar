import { act, renderHook } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'
import { bufferSession } from '@/entries/buffer/buffer-session'
import { useReadOnlyReason } from '@/features/editor/hooks/appearance/use-read-only-reason'

afterEach(() => bufferSession.setState({ readOnlyReason: null }))

describe('useReadOnlyReason', () => {
  it('is null while the shell names no reason and follows the one it passes', () => {
    const { result } = renderHook(() => useReadOnlyReason())
    expect(result.current).toBeNull()

    act(() => bufferSession.setState({ readOnlyReason: 'Read-only: this branch is locked' }))
    expect(result.current).toBe('Read-only: this branch is locked')

    act(() => bufferSession.setState({ readOnlyReason: null }))
    expect(result.current).toBeNull()
  })
})
