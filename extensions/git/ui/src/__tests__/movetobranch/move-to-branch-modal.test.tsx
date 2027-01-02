import { modal, request } from '@crowbar/pane-sdk'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { MoveOptions } from '@/movetobranch/move-options'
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
const app = { key: 'repo:/app', label: 'app' }

const inside: MoveOptions = { inRepository: true, repositories: [web], changedFiles: 0 }
const outside: MoveOptions = { inRepository: false, repositories: [web, app], changedFiles: 0 }

function serve(options: unknown, problem: unknown = ''): void {
  requestMock.mockImplementation(async (action) => {
    if (action === 'git.move-to-branch-options') return options
    if (problem instanceof Error) throw problem
    return { problem }
  })
}

const nameField = () => screen.findByLabelText<HTMLInputElement>('Branch name')
const move = () => screen.getByRole<HTMLButtonElement>('button', { name: 'Move' })

beforeEach(() => {
  requestMock.mockReset()
  closeMock.mockReset()
  paramsMock.mockReset().mockReturnValue({ thread: 't' })
})

describe('MoveToBranchModal', () => {
  it('asks a thread in a repository only for a name, which may stay empty', async () => {
    serve(inside)
    render(<MoveToBranchModal />)

    expect((await nameField()).value).toBe('')
    expect(screen.queryByLabelText('Repository')).toBeNull()
    fireEvent.click(move())

    await waitFor(() =>
      expect(closeMock).toHaveBeenCalledWith({ value: { name: '', repository: '' } }),
    )
  })

  it('confirms only after the name was checked, without the spaces around it', async () => {
    serve(inside)
    render(<MoveToBranchModal />)

    const field = await nameField()
    fireEvent.change(field, { target: { value: ' feat/login ' } })
    fireEvent.keyDown(field, { key: 'Enter' })

    const value = { name: 'feat/login', repository: '' }
    await waitFor(() => expect(closeMock).toHaveBeenCalledWith({ value }))
    expect(requestMock).toHaveBeenLastCalledWith('git.move-to-branch-check', value)
  })

  it.each([
    ['a taken name', 'A branch named main already exists.', 'A branch named main already exists.'],
    ['a failed check', new Error('denied'), 'Could not check the name. Try again.'],
    ['an answer it cannot read', 7, 'Could not check the name. Try again.'],
  ])('says %s at the field and stays open until it is edited', async (_, problem, said) => {
    serve(inside, problem)
    render(<MoveToBranchModal />)

    const field = await nameField()
    fireEvent.change(field, { target: { value: 'main' } })
    fireEvent.click(move())

    expect((await screen.findByRole('alert')).textContent).toBe(said)
    expect(field.getAttribute('aria-invalid')).toBe('true')
    expect(closeMock).not.toHaveBeenCalled()
    fireEvent.change(field, { target: { value: 'main-2' } })
    expect(screen.queryByRole('alert')).toBeNull()
  })

  it('has the only repository of the space chosen already', async () => {
    serve({ ...outside, repositories: [web] })
    render(<MoveToBranchModal />)

    expect((await screen.findByLabelText<HTMLSelectElement>('Repository')).value).toBe(web.key)
    fireEvent.click(move())

    await waitFor(() =>
      expect(closeMock).toHaveBeenCalledWith({ value: { name: '', repository: web.key } }),
    )
  })

  it('waits for a choice between several repositories and confirms with it', async () => {
    serve(outside)
    render(<MoveToBranchModal />)

    const choice = await screen.findByLabelText('Repository')
    expect(move().disabled).toBe(true)
    fireEvent.change(choice, { target: { value: app.key } })
    fireEvent.click(move())

    await waitFor(() =>
      expect(closeMock).toHaveBeenCalledWith({ value: { name: '', repository: app.key } }),
    )
  })

  it('offers nothing to confirm in a space without a repository', async () => {
    serve({ ...outside, repositories: [] })
    render(<MoveToBranchModal />)

    expect(await screen.findByText('This space has no repository yet.')).toBeTruthy()
    expect(screen.queryByRole('button', { name: 'Move' })).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: 'Cancel' }))
    expect(closeMock).toHaveBeenCalledWith()
  })

  it.each([
    [0, null],
    [1, '1 uncommitted file stays where it is.'],
    [3, '3 uncommitted files stay where they are.'],
  ])('with %i uncommitted files says %s', async (changedFiles, line) => {
    serve({ ...inside, changedFiles })
    render(<MoveToBranchModal />)
    await nameField()

    expect(screen.queryByText(/uncommitted/)?.textContent ?? null).toBe(line)
  })

  it.each([
    [{ thread: 't', working: 'true' }, true],
    [{ thread: 't' }, false],
  ])('opened with %j says that it waits for the turn: %s', async (params, said) => {
    paramsMock.mockReturnValue(params)
    serve(inside)
    render(<MoveToBranchModal />)
    await nameField()

    expect(screen.queryByText('The thread moves when its turn ends.') !== null).toBe(said)
  })

  it.each([[null], [{ inRepository: true }], [{ ...inside, repositories: [{ key: 1 }] }]])(
    'refuses the unreadable options %j and offers nothing to confirm',
    async (options) => {
      serve(options)
      render(<MoveToBranchModal />)

      expect((await screen.findByRole('alert')).textContent).toBe('Could not read the repository.')
      expect(screen.queryByRole('button', { name: 'Move' })).toBeNull()
    },
  )
})
