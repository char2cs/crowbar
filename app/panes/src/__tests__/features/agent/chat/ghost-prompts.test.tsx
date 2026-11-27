import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { GhostPrompts } from '@/features/agent/chat/ghost-prompts'

describe('GhostPrompts', () => {
  it('names what a first instruction should say', () => {
    render(<GhostPrompts />)
    expect(screen.getAllByRole('term').map((term) => term.textContent)).toEqual([
      'GOAL',
      'WHERE',
      'KEEP',
    ])
    expect(screen.getByText('What is different when this is finished.')).toBeInTheDocument()
  })
})
