import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { listed } from '@/__tests__/__fixtures__/listed'
import { CommitForm } from '@/changes/commit/commit-form'
import type { MergeBox } from '@/changes/merge/card/merge-box'
import type { MergeCardState } from '@/changes/merge/card/merge-card-state'

const BOX: MergeBox = {
  parent: 'main',
  merged: false,
  strategy: 'merge',
  blocked: null,
  uncommitted: 2,
  work: 'idle',
  working: null,
  error: null,
}

const COMPLETE = {
  files: [listed('a.ts'), listed('b.ts')],
  loaded: true,
  complete: true,
  failed: false,
  refresh: vi.fn(),
}

function card(overrides: Partial<MergeCardState> = {}): MergeCardState {
  return {
    box: BOX,
    message: '',
    skipped: new Set(),
    uncommitted: COMPLETE,
    ticked: 2,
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
    ['one ticked', { message: 'fix', ticked: 1 }, 'Commit 1 change', false],
    ['none ticked', { message: 'fix', ticked: 0 }, 'Commit 0 changes', true],
    ['files still to come', { message: 'fix', ticked: null }, 'Commit', true],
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

  it('lists the uncommitted files with the skipped ones unticked and toggles on click', () => {
    const togglePath = vi.fn()
    render(<CommitForm card={card({ skipped: new Set(['b.ts']), togglePath })} />)
    const boxes = screen.getAllByRole<HTMLInputElement>('checkbox')
    expect(boxes.map((box) => box.checked)).toEqual([true, false])
    fireEvent.click(boxes[1])
    expect(togglePath).toHaveBeenCalledWith('b.ts')
  })

  it('says when more files are still to come', () => {
    render(<CommitForm card={card({ uncommitted: { ...COMPLETE, complete: false } })} />)
    expect(screen.getByText('Loading the rest of the uncommitted files…')).toBeTruthy()
  })

  it('says when the files could not be loaded, and tries again', () => {
    const refresh = vi.fn()
    const uncommitted = { ...COMPLETE, complete: false, failed: true, refresh }
    render(<CommitForm card={card({ uncommitted })} />)
    expect(screen.getByText('Not all of the uncommitted files could be loaded.')).toBeTruthy()
    expect(screen.queryByText(/^Loading/)).toBeNull()

    fireEvent.click(screen.getByRole('button', { name: 'Try again' }))

    expect(refresh).toHaveBeenCalledTimes(1)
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
