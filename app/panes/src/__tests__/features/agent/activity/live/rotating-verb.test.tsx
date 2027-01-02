import { act, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { VERB_ROTATION_MS, verbAt } from '@/features/agent/activity/lib/verbs'
import { RotatingVerb } from '@/features/agent/activity/live/rotating-verb'

afterEach(() => vi.useRealTimers())

describe('RotatingVerb', () => {
  it('is announced once as Working, and rotates out of the spoken text', () => {
    vi.useFakeTimers()
    render(<RotatingVerb />)
    const spoken = screen.getByText('Working')
    expect(spoken.closest('[aria-hidden="true"]')).toBeNull()
    expect(screen.getByText(`${verbAt(0)}…`)).toHaveAttribute('aria-hidden', 'true')
    act(() => void vi.advanceTimersByTime(VERB_ROTATION_MS))
    expect(screen.getByText(`${verbAt(1)}…`)).toHaveAttribute('aria-hidden', 'true')
    expect(screen.getByText('Working')).toBe(spoken)
  })
})
