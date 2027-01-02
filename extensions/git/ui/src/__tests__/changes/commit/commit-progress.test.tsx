import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { cardState } from '@/__tests__/__fixtures__/phone/merge-card-state'
import { CommitProgress } from '@/changes/commit/commit-progress'

const READ = cardState().uncommitted

describe('CommitProgress', () => {
  it.each([
    ['every file is read', {}, ''],
    ['more are to come', { complete: false }, 'Loading the rest of the uncommitted files…'],
    ['the read failed', { failed: true }, 'Not all of the uncommitted files could be loaded.'],
  ])('when %s says so', (_name, over, words) => {
    const { container } = render(<CommitProgress uncommitted={{ ...READ, ...over }} />)
    expect(container.textContent?.replace('Try again', '')).toBe(words)
  })

  it('reads again on Try again', () => {
    const refresh = vi.fn()
    render(<CommitProgress uncommitted={{ ...READ, failed: true, refresh }} />)
    fireEvent.click(screen.getByRole('button', { name: 'Try again' }))
    expect(refresh).toHaveBeenCalled()
  })
})
