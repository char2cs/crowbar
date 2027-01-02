import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { BOX, cardState } from '@/__tests__/__fixtures__/phone/merge-card-state'
import { MergeSection } from '@/changes/phone/card/merge-section'
import type { MergeCardState } from '@/changes/merge/card/merge-card-state'

function opened(card: MergeCardState) {
  render(<MergeSection card={card} />)
  fireEvent.click(screen.getByRole('button', { expanded: false }))
}

describe('MergeSection', () => {
  it('is closed at first and holds the kinds and the button', () => {
    const card = cardState()
    render(<MergeSection card={card} />)
    expect(screen.queryByRole('combobox')).toBeNull()

    fireEvent.click(screen.getByRole('button', { name: 'Merge into main' }))
    expect(screen.getByRole('combobox')).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: 'Create merge commit' }))
    expect(card.merge).toHaveBeenCalled()
  })

  it('says why a merge is not possible', () => {
    const blocked = 'Commit your changes first.'
    const notes = [{ text: blocked, tone: 'muted' as const }]
    opened(cardState({ box: { ...BOX, blocked }, notes }))
    expect(screen.getByText(blocked)).toBeTruthy()
    const button = screen.getByRole<HTMLButtonElement>('button', { name: 'Create merge commit' })
    expect(button.disabled).toBe(true)
  })

  it.each([
    ['a parent on no branch', { parent: '' }, 'Merge', 1],
    ['a merged branch', { merged: true }, 'Merged into main', 0],
  ])('has no button to merge %s', (_name, over, title, heads) => {
    render(<MergeSection card={cardState({ box: { ...BOX, ...over } })} />)
    expect(screen.getByText(title)).toBeTruthy()
    const head = screen.queryAllByRole('button')
    expect(head).toHaveLength(heads)
    head.forEach((button) => fireEvent.click(button))
    expect(screen.queryByRole('combobox')).toBeNull()
  })

  it('says why the parent cannot be merged into', () => {
    const notes = [{ text: 'The parent is not on a branch.', tone: 'muted' as const }]
    opened(cardState({ box: { ...BOX, parent: '' }, notes }))
    expect(screen.getByText('The parent is not on a branch.')).toBeTruthy()
  })
})
