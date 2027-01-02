import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { LiveHeading } from '@/features/agent/activity/live/live-heading'

describe('LiveHeading', () => {
  it('announces what it says politely', () => {
    render(<LiveHeading>Reading a.ts</LiveHeading>)
    expect(screen.getByText('Reading a.ts')).toHaveAttribute('aria-live', 'polite')
  })
})
