import { modal, request } from '@crowbar/pane-sdk'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { MoveForm } from '@/movetobranch/move-form'
import type { MoveOptions } from '@/movetobranch/move-options'

vi.mock('@crowbar/pane-sdk', () => ({ request: vi.fn(), modal: { close: vi.fn() } }))

const requestMock = vi.mocked(request)
const closeMock = vi.mocked(modal.close)

const web = { key: 'repo:/web', label: 'web' }
const app = { key: 'repo:/app', label: 'app' }
const inside: MoveOptions = { inRepository: true, repositories: [web], changedFiles: 0 }
const outside: MoveOptions = { inRepository: false, repositories: [web, app], changedFiles: 0 }

const show = (options: MoveOptions, working = false) =>
  render(<MoveForm options={options} working={working} />)
const nameField = () => screen.getByLabelText<HTMLInputElement>('Branch name')
const move = () => screen.getByRole<HTMLButtonElement>('button', { name: 'Move' })

beforeEach(() => {
  requestMock.mockReset().mockResolvedValue({ problem: '' })
  closeMock.mockReset()
})

describe('MoveForm', () => {
  it('asks a thread in a repository only for a name, and Enter confirms', async () => {
    show(inside)
    expect(screen.queryByLabelText('Repository')).toBeNull()

    fireEvent.change(nameField(), { target: { value: 'feat' } })
    fireEvent.keyDown(nameField(), { key: 'Enter' })

    const value = { name: 'feat', repository: '' }
    await waitFor(() => expect(closeMock).toHaveBeenCalledExactlyOnceWith({ value }))
  })

  it('says a taken name at the field and stays open', async () => {
    requestMock.mockResolvedValue({ problem: 'A branch named main already exists.' })
    show(inside)

    fireEvent.change(nameField(), { target: { value: 'main' } })
    fireEvent.click(move())

    const alert = await screen.findByRole('alert')
    expect(alert.textContent).toBe('A branch named main already exists.')
    expect(nameField().getAttribute('aria-describedby')).toBe(alert.id)
    expect(closeMock).not.toHaveBeenCalled()
  })

  it('lets a thread outside choose between several repositories', async () => {
    show(outside)
    expect(move().disabled).toBe(true)

    fireEvent.change(screen.getByLabelText('Repository'), { target: { value: app.key } })
    fireEvent.click(move())

    const value = { name: '', repository: app.key }
    await waitFor(() => expect(closeMock).toHaveBeenCalledExactlyOnceWith({ value }))
  })

  it('has the only repository chosen already', () => {
    show({ ...outside, repositories: [web] })

    expect(screen.getByLabelText<HTMLSelectElement>('Repository').value).toBe(web.key)
    expect(move().disabled).toBe(false)
  })

  it.each([
    [0, false, null, false],
    [3, false, '3 uncommitted files stay where they are.', false],
    [0, true, null, true],
  ])('with %i changed files and working %s says so', (changedFiles, working, files, waits) => {
    show({ ...inside, changedFiles }, working)

    expect(screen.queryByText(/uncommitted/)?.textContent ?? null).toBe(files)
    expect(screen.queryByText('The thread moves when its turn ends.') !== null).toBe(waits)
  })

  it('closes Cancel with no result', () => {
    show(inside)

    fireEvent.click(screen.getByRole('button', { name: 'Cancel' }))

    expect(closeMock).toHaveBeenCalledExactlyOnceWith()
  })
})
