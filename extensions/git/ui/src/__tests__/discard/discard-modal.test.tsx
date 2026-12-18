import { modal, request } from '@crowbar/pane-sdk'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { DiscardModal } from '@/discard/discard-modal'
import type { DiscardRisk } from '@/discard/risk/discard-risk'

vi.mock('@crowbar/pane-sdk', () => ({
  request: vi.fn(),
  modal: { params: vi.fn(), close: vi.fn(), setTitle: vi.fn() },
}))

const requestMock = vi.mocked(request)
const closeMock = vi.mocked(modal.close)
const setTitleMock = vi.mocked(modal.setTitle)

function risk(overrides: Partial<DiscardRisk> = {}): DiscardRisk {
  return {
    label: 'Round prices to cents',
    branch: 'feature/pricing-rounding',
    defaultBranch: false,
    uncommittedFiles: 2,
    unmergedCommits: 0,
    ...overrides,
  }
}

beforeEach(() => {
  requestMock.mockReset()
  closeMock.mockReset()
  setTitleMock.mockReset()
  vi.mocked(modal.params).mockReturnValue({ folder: 'f-1' })
})

describe('DiscardModal', () => {
  it('shows the counts, sets the title and asks git for this folder', async () => {
    requestMock.mockResolvedValue(risk({ unmergedCommits: 1 }))

    render(<DiscardModal />)

    expect(await screen.findByText('2 uncommitted files · 1 unmerged commit')).toBeTruthy()
    expect(requestMock).toHaveBeenCalledWith('git.work-at-risk', {
      folder: 'f-1',
      dropBranch: false,
    })
    await waitFor(() =>
      expect(setTitleMock).toHaveBeenCalledWith(
        'Delete workspace “Round prices to cents” and lose work?',
      ),
    )
  })

  it.each([
    [false, true],
    [true, false],
  ])('with default branch %s the drop-branch box shows: %s', async (defaultBranch, shown) => {
    requestMock.mockResolvedValue(risk({ defaultBranch }))

    render(<DiscardModal />)
    await screen.findByText('2 uncommitted files')

    const box = screen.queryByLabelText('Also delete branch feature/pricing-rounding')
    expect(box !== null).toBe(shown)
  })

  it('counts again with the branch dropped when the box is ticked and closes with that choice', async () => {
    requestMock.mockResolvedValueOnce(risk())
    requestMock.mockResolvedValueOnce(risk({ unmergedCommits: 3 }))
    render(<DiscardModal />)

    fireEvent.click(await screen.findByLabelText('Also delete branch feature/pricing-rounding'))

    await screen.findByText('2 uncommitted files · 3 unmerged commits')
    expect(requestMock).toHaveBeenLastCalledWith('git.work-at-risk', {
      folder: 'f-1',
      dropBranch: true,
    })
    fireEvent.click(screen.getByText('Delete anyway'))
    expect(closeMock).toHaveBeenCalledWith({
      value: { dropBranch: true },
      consent: 'discard-work-at-risk',
    })
  })

  it('closes Delete anyway with the branch kept by default', async () => {
    requestMock.mockResolvedValue(risk())
    render(<DiscardModal />)
    await screen.findByText('2 uncommitted files')

    fireEvent.click(screen.getByText('Delete anyway'))

    expect(closeMock).toHaveBeenCalledWith({
      value: { dropBranch: false },
      consent: 'discard-work-at-risk',
    })
  })

  it('closes Cancel with no result', async () => {
    requestMock.mockResolvedValue(risk())
    render(<DiscardModal />)
    await screen.findByText('2 uncommitted files')

    fireEvent.click(screen.getByText('Cancel'))

    expect(closeMock).toHaveBeenCalledWith()
  })

  it('never says folder', async () => {
    requestMock.mockResolvedValue(risk())
    const { container } = render(<DiscardModal />)
    await screen.findByText('2 uncommitted files')

    expect(container.textContent?.toLowerCase()).not.toContain('folder')
  })

  it('refuses Delete anyway until the counts are read and reports a failed read', async () => {
    requestMock.mockRejectedValue(new Error('denied'))

    render(<DiscardModal />)

    await waitFor(() => expect(screen.getByRole('alert')).toBeTruthy())
    const confirm = screen.getByText('Delete anyway') as HTMLButtonElement
    expect(confirm.disabled).toBe(true)
  })
})
