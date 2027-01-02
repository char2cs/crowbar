import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { BOX, cardState } from '@/__tests__/__fixtures__/phone/merge-card-state'
import { MergeChoice } from '@/changes/merge/card/merge-choice'

describe('MergeChoice', () => {
  it.each([
    ['squash' as const, 'Squash & merge'],
    ['rebase' as const, 'Rebase & merge'],
  ])('with %s chosen merges by a button reading %s', (strategy, label) => {
    const card = cardState({ box: { ...BOX, strategy } })
    render(<MergeChoice card={card} />)
    fireEvent.click(screen.getByRole('button', { name: label }))
    expect(card.merge).toHaveBeenCalled()
  })
})
