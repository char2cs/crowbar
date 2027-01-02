import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { cardState } from '@/__tests__/__fixtures__/phone/merge-card-state'
import { CommitFields } from '@/changes/commit/commit-fields'

describe('CommitFields', () => {
  it.each([
    ['Enter', false, 1],
    ['Enter with shift', true, 0],
  ])('on %s commits %i times', (_name, shiftKey, times) => {
    const card = cardState({ message: 'fix' })
    render(<CommitFields card={card} />)
    fireEvent.keyDown(screen.getByRole('textbox'), { key: 'Enter', shiftKey })
    expect(card.commit).toHaveBeenCalledTimes(times)
  })
})
