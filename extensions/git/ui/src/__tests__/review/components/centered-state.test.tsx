import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { CenteredState } from '@/review/components/centered-state'

describe('CenteredState', () => {
  it('renders its children', () => {
    render(
      <CenteredState>
        <span>Nothing here</span>
      </CenteredState>,
    )

    expect(screen.getByText('Nothing here')).toBeTruthy()
  })
})
