import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { MergeNotesList } from '@/changes/components/merge-notes-list'

describe('MergeNotesList', () => {
  it('writes each note in order', () => {
    render(
      <MergeNotesList
        notes={[
          { text: 'parent is locked', tone: 'muted' },
          { text: 'broke', tone: 'negative' },
        ]}
      />,
    )
    expect(screen.getAllByText(/./).map((note) => note.textContent)).toEqual([
      'parent is locked',
      'broke',
    ])
  })

  it('writes nothing without notes', () => {
    const { container } = render(<MergeNotesList notes={[]} />)
    expect(container.textContent).toBe('')
  })
})
