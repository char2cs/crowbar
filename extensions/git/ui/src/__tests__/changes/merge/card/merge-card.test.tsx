import { request } from '@crowbar/pane-sdk'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { MergeCard } from '@/changes/merge/card/merge-card'
import type { MergeBox } from '@/changes/merge/card/merge-box'

vi.mock('@crowbar/pane-sdk', () => ({ request: vi.fn() }))

const requestMock = vi.mocked(request)

const BOX: MergeBox = {
  parent: 'main',
  merged: false,
  strategy: 'merge',
  blocked: null,
  uncommitted: [],
  work: 'idle',
  working: null,
  error: null,
}

function mount(overrides: Partial<MergeBox> = {}) {
  const refresh = vi.fn()
  render(<MergeCard folderId="f1" box={{ ...BOX, ...overrides }} refresh={refresh} />)
  return refresh
}

beforeEach(() => {
  requestMock.mockReset()
  requestMock.mockResolvedValue(null)
})

describe('MergeCard', () => {
  it('titles the card by the parent and merges with the stored strategy', async () => {
    const refresh = mount({ strategy: 'squash' })
    expect(screen.getByText('Merge into main')).toBeTruthy()

    fireEvent.click(screen.getByRole('button', { name: 'Squash & merge' }))

    expect(requestMock).toHaveBeenCalledWith('git.merge', { workspace: 'f1' })
    await waitFor(() => expect(refresh).toHaveBeenCalled())
  })

  it('has no Stop and merge and no delete-branch option', () => {
    mount({ uncommitted: ['a.ts'], working: 'The agent is working' })
    expect(screen.queryByText(/stop and merge/i)).toBeNull()
    expect(screen.queryByText(/delete this branch/i)).toBeNull()
    expect(screen.getByText('The agent is working')).toBeTruthy()
  })

  it.each([
    ['a locked parent', { blocked: 'main is locked' }, 'main is locked'],
    [
      'conflicts',
      { blocked: 'Conflicts with main — resolve them first.' },
      'Conflicts with main — resolve them first.',
    ],
  ])('%s disables the merge and says why', (_name, overrides, reason) => {
    mount(overrides)
    expect(
      screen.getByRole<HTMLButtonElement>('button', { name: 'Create merge commit' }).disabled,
    ).toBe(true)
    expect(screen.getByText(reason)).toBeTruthy()
  })

  it('keeps no conflict note of its own after a merge that ran into one', async () => {
    requestMock.mockResolvedValue({ conflictsPending: true })
    const refresh = mount()

    fireEvent.click(screen.getByRole('button', { name: 'Create merge commit' }))

    await waitFor(() => expect(refresh).toHaveBeenCalled())
    expect(screen.queryByText(/Conflicts with/)).toBeNull()
  })

  it('offers no merge into a parent that is on no branch and says so', () => {
    mount({ parent: '', uncommitted: ['a.ts'] })
    expect(screen.getByText('Merge')).toBeTruthy()
    expect(
      screen.getByText('The parent is not on a branch. Check one out there, then merge again.'),
    ).toBeTruthy()
    expect(screen.queryByRole('button', { name: 'Create merge commit' })).toBeNull()
    expect(screen.getByRole('button', { name: 'Commit 1 change' })).toBeTruthy()
  })

  it('a merged branch shows only its title', () => {
    mount({ merged: true })
    expect(screen.getByText('Merged into main')).toBeTruthy()
    expect(screen.queryByRole('button')).toBeNull()
  })

  it('stores a strategy chosen in the card', () => {
    mount()
    fireEvent.change(screen.getByRole('combobox'), { target: { value: 'rebase' } })
    expect(requestMock).toHaveBeenCalledWith('git.set-merge-strategy', {
      workspace: 'f1',
      strategy: 'rebase',
    })
  })

  it('offers the commit form only while there are uncommitted files', () => {
    mount({ uncommitted: ['a.ts'] })
    expect(screen.getByPlaceholderText('Describe the change…')).toBeTruthy()
  })
})
