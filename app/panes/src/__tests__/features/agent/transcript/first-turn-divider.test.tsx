import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { FirstTurnDivider } from '@/features/agent/transcript/first-turn-divider'

describe('FirstTurnDivider', () => {
  it('draws a separator between the first turn and what follows', () => {
    render(<FirstTurnDivider />)
    expect(screen.getByTestId('agent-first-turn-divider')).toHaveAttribute('role', 'separator')
  })
})
