import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { CommitForm } from '@/changes/commit/commit-form'
import type { MergeBox } from '@/changes/merge/card/merge-box'
import type { MergeCardState } from '@/changes/merge/card/merge-card-state'

const BOX: MergeBox = {
  parent: 'main',
  merged: false,
  strategy: 'merge',
  blocked: null,
  uncommitted: ['a.ts', 'b.ts'],
  work: 'idle',
  working: null,
  error: null,
}

function card(overrides: Partial<MergeCardState> = {}): MergeCardState {
  return {
    box: BOX,
    message: '',
    skipped: new Set(),
    paths: ['a.ts', 'b.ts'],
    notes: [],
    setMessage: vi.fn(),
    togglePath: vi.fn(),
    commit: vi.fn(),
    merge: vi.fn(),
    chooseStrategy: vi.fn(),
    ...overrides,
  }
}

describe('CommitForm', () => {
  it.each([
    ['nothing written', { message: '' }, 'Commit 2 changes', true],
    ['a message', { message: 'fix' }, 'Commit 2 changes', false],
    ['one ticked', { message: 'fix', paths: ['a.ts'] }, 'Commit 1 change', false],
    ['none ticked', { message: 'fix', paths: [] }, 'Commit 0 changes', true],
    [
      'a commit running',
      { message: 'fix', box: { ...BOX, work: 'committing' as const } },
      'Committing…',
      true,
    ],
  ])('with %s the button reads %s', (_name, overrides, label, disabled) => {
    render(<CommitForm card={card(overrides)} />)
    const button = screen.getByRole<HTMLButtonElement>('button')
    expect(button.textContent).toBe(label)
    expect(button.disabled).toBe(disabled)
  })

  it('lists the uncommitted paths with the skipped ones unticked and toggles on click', () => {
    const togglePath = vi.fn()
    render(<CommitForm card={card({ skipped: new Set(['b.ts']), togglePath })} />)
    const boxes = screen.getAllByRole<HTMLInputElement>('checkbox')
    expect(boxes.map((box) => box.checked)).toEqual([true, false])
    fireEvent.click(boxes[1])
    expect(togglePath).toHaveBeenCalledWith('b.ts')
  })

  it.each([
    ['Enter', { key: 'Enter' }, 1],
    ['Shift+Enter', { key: 'Enter', shiftKey: true }, 0],
    ['another key', { key: 'a' }, 0],
  ])('%s in the message commits %i time(s)', (_name, key, times) => {
    const commit = vi.fn()
    const setMessage = vi.fn()
    render(<CommitForm card={card({ message: 'fix', commit, setMessage })} />)
    const field = screen.getByPlaceholderText('Describe the change…')
    fireEvent.keyDown(field, key)
    expect(commit).toHaveBeenCalledTimes(times)
    fireEvent.change(field, { target: { value: 'more' } })
    expect(setMessage).toHaveBeenCalledWith('more')
  })

  it('commits when the button is clicked', () => {
    const commit = vi.fn()
    render(<CommitForm card={card({ message: 'fix', commit })} />)
    fireEvent.click(screen.getByRole('button'))
    expect(commit).toHaveBeenCalledTimes(1)
  })
})
