import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { LoadingSpinner } from '@/review/components/controls/loading-spinner'

describe('LoadingSpinner', () => {
  it.each([
    { label: undefined, shown: 'Loading' },
    { label: 'Loading branch diff', shown: 'Loading branch diff' },
  ])('announces "$shown" as a status', ({ label, shown }) => {
    render(<LoadingSpinner label={label} />)

    expect(screen.getByRole('status').textContent).toBe(shown)
  })
})
