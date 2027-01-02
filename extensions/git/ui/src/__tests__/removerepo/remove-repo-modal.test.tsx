import { modal, request } from '@crowbar/pane-sdk'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { RemoveRepoModal } from '@/removerepo/remove-repo-modal'
import type { RepoRisk } from '@/removerepo/repo-risk'

vi.mock('@crowbar/pane-sdk', () => ({
  request: vi.fn(),
  modal: { close: vi.fn(), setTitle: vi.fn() },
  followTheme: vi.fn(),
  events: { on: vi.fn(() => () => {}) },
  page: vi.fn(),
}))

const requestMock = vi.mocked(request)
const closeMock = vi.mocked(modal.close)
const setTitleMock = vi.mocked(modal.setTitle)

function risk(overrides: Partial<RepoRisk> = {}): RepoRisk {
  return { uncommittedFiles: 0, unmergedCommits: 0, branches: [], threads: 0, ...overrides }
}

function serve(count: RepoRisk | Error): void {
  requestMock.mockImplementation(async (action) => {
    if (action === 'git.folder-label') return 'billing'
    if (count instanceof Error) throw count
    return count
  })
}

beforeEach(() => {
  requestMock.mockReset()
  closeMock.mockReset()
  setTitleMock.mockReset()
})

describe('RemoveRepoModal', () => {
  it('opens on develop text without the word folder and names the repository in its body', async () => {
    serve(risk())

    const { container } = render(<RemoveRepoModal />)

    expect(await screen.findByText('Repository “billing”')).toBeTruthy()
    await waitFor(() => expect(setTitleMock).toHaveBeenCalledWith('Delete repository?'))
    expect(screen.getByText('All workspaces in this repository will be deleted.')).toBeTruthy()
    expect(screen.getByText('Delete repository')).toBeTruthy()
    expect(container.textContent?.toLowerCase()).not.toContain('folder')
  })

  it('does not offer the delete while the repository name is still loading', async () => {
    requestMock.mockImplementation(() => new Promise<never>(() => {}))

    render(<RemoveRepoModal />)

    await waitFor(() => expect(requestMock).toHaveBeenCalled())
    const confirm = screen.getByRole<HTMLButtonElement>('button', { name: 'Delete repository' })
    expect(confirm.disabled).toBe(true)
  })

  it('says the name could not be read and reads it again on the next press, deleting nothing', async () => {
    requestMock.mockRejectedValueOnce(new Error('denied'))
    requestMock.mockResolvedValueOnce('billing')
    render(<RemoveRepoModal />)
    const alert = await screen.findByRole('alert')
    expect(alert.textContent).toBe('Could not read the repository’s name')

    fireEvent.click(screen.getByRole('button', { name: 'Delete repository' }))

    expect(await screen.findByText('Repository “billing”')).toBeTruthy()
    expect(screen.queryByRole('alert')).toBeNull()
    expect(requestMock).not.toHaveBeenCalledWith('git.work-at-risk', {})
    expect(closeMock).not.toHaveBeenCalled()
  })

  it('closes with a result and no consent when nothing is at risk', async () => {
    serve(risk())
    render(<RemoveRepoModal />)

    await screen.findByText('Repository “billing”')
    fireEvent.click(screen.getByText('Delete repository'))

    await waitFor(() => expect(closeMock).toHaveBeenCalledWith({ value: {} }))
    expect(requestMock).toHaveBeenLastCalledWith('git.work-at-risk', {})
    expect(requestMock).toHaveBeenCalledTimes(2)
  })

  it.each([[{ uncommittedFiles: 2 }], [{ unmergedCommits: 1 }]])(
    'swaps to the lose-work confirm when work is at risk %j',
    async (counts) => {
      serve(risk(counts))
      render(<RemoveRepoModal />)

      await screen.findByText('Repository “billing”')
      fireEvent.click(screen.getByText('Delete repository'))

      await screen.findByText('Delete anyway')
      await waitFor(() =>
        expect(setTitleMock).toHaveBeenLastCalledWith('Delete repository and lose work?'),
      )
      expect(closeMock).not.toHaveBeenCalled()
      expect(
        screen.getByText(
          'This work exists nowhere else — not on another branch, a remote or a tag.',
        ),
      ).toBeTruthy()
    },
  )

  it('lists every branch with its own work at risk', async () => {
    serve(
      risk({
        uncommittedFiles: 2,
        unmergedCommits: 1,
        branches: [
          { branch: 'feat/a', risk: { uncommittedFiles: 2, unmergedCommits: 0 } },
          { branch: 'feat/b', risk: { uncommittedFiles: 0, unmergedCommits: 1 } },
        ],
      }),
    )
    render(<RemoveRepoModal />)
    expect(screen.queryByRole('list')).toBeNull()

    await screen.findByText('Repository “billing”')
    fireEvent.click(screen.getByText('Delete repository'))

    const items = await screen.findAllByRole('listitem')
    expect(items.map((item) => item.textContent)).toEqual([
      'feat/a2 uncommitted files',
      'feat/b1 unmerged commit',
    ])
  })

  it.each([
    [1, '1 thread is deleted with this repository.'],
    [3, '3 threads are deleted with this repository.'],
  ])('says how many threads go with the work: %i', async (threads, line) => {
    serve(risk({ uncommittedFiles: 2, threads }))
    render(<RemoveRepoModal />)

    await screen.findByText('Repository “billing”')
    fireEvent.click(screen.getByText('Delete repository'))

    expect(await screen.findByText(line)).toBeTruthy()
  })

  it('closes Delete anyway with discard consent and keep resume-consent', async () => {
    serve(risk({ uncommittedFiles: 2 }))
    render(<RemoveRepoModal />)
    await screen.findByText('Repository “billing”')
    fireEvent.click(screen.getByText('Delete repository'))

    fireEvent.click(await screen.findByText('Delete anyway'))

    expect(closeMock).toHaveBeenCalledWith({
      value: {},
      consent: 'discard-work-at-risk',
      'resume-consent': 'keep-work-at-risk',
    })
  })

  it('closes Cancel with no result', () => {
    serve(risk())
    render(<RemoveRepoModal />)

    fireEvent.click(screen.getByText('Cancel'))

    expect(closeMock).toHaveBeenCalledWith()
  })

  it('reports a failed count and keeps the modal open', async () => {
    serve(new Error('denied'))
    render(<RemoveRepoModal />)

    await screen.findByText('Repository “billing”')
    fireEvent.click(screen.getByText('Delete repository'))

    await screen.findByRole('alert')
    expect(closeMock).not.toHaveBeenCalled()
  })
})
