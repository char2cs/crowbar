import { modal, request } from '@crowbar/pane-sdk'
import { fireEvent, render, screen } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { MoveToBranchModal } from '@/movetobranch/move-to-branch-modal'

vi.mock('@crowbar/pane-sdk', () => ({
  request: vi.fn(),
  modal: { close: vi.fn(), params: vi.fn() },
  followTheme: vi.fn(),
  page: vi.fn(),
}))

const requestMock = vi.mocked(request)
const closeMock = vi.mocked(modal.close)
const paramsMock = vi.mocked(modal.params)

const web = { key: 'repo:/web', label: 'web' }
const inside = { inRepository: true, repositories: [web], changedFiles: 0 }
const outside = { ...inside, inRepository: false }
const LEAD = 'The thread gets a new branch with its own worktree.'
const WAITS = 'The thread moves when its turn ends.'

const offersMove = () => screen.queryByRole('button', { name: 'Move' }) !== null

beforeEach(() => {
  requestMock.mockReset()
  closeMock.mockReset()
  paramsMock.mockReset().mockReturnValue({ thread: 't' })
})

describe('MoveToBranchModal', () => {
  it.each([
    ['in a repository', inside, LEAD, true],
    ['outside, with a repository in the space', outside, LEAD, true],
    [
      'outside, with none',
      { ...outside, repositories: [] },
      'This space has no repository yet.',
      false,
    ],
    ['with options it cannot read', null, 'Could not read the repository.', false],
  ])('%s says %s', async (_, options, said, offered) => {
    requestMock.mockResolvedValue(options)
    render(<MoveToBranchModal />)

    expect(await screen.findByText(said)).toBeTruthy()
    expect(offersMove()).toBe(offered)
    fireEvent.click(screen.getByRole('button', { name: 'Cancel' }))
    expect(closeMock).toHaveBeenCalledExactlyOnceWith()
  })

  it.each([
    [{ thread: 't', working: 'true' }, true],
    [{ thread: 't' }, false],
  ])('opened with %j says that it waits for the turn: %s', async (params, waits) => {
    paramsMock.mockReturnValue(params)
    requestMock.mockResolvedValue(inside)
    render(<MoveToBranchModal />)
    await screen.findByText(LEAD)

    expect(screen.queryByText(WAITS) !== null).toBe(waits)
  })
})
