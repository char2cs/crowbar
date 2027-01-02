import { modal, request } from '@crowbar/pane-sdk'
import { act, renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { MoveOptions } from '@/movetobranch/move-options'
import { useMoveForm } from '@/movetobranch/use-move-form'

vi.mock('@crowbar/pane-sdk', () => ({ request: vi.fn(), modal: { close: vi.fn() } }))

const requestMock = vi.mocked(request)
const closeMock = vi.mocked(modal.close)

const web = { key: 'repo:/web', label: 'web' }
const app = { key: 'repo:/app', label: 'app' }
const inside: MoveOptions = { inRepository: true, repositories: [web], changedFiles: 0 }
const outside: MoveOptions = { inRepository: false, repositories: [web, app], changedFiles: 0 }

const formOf = (options: MoveOptions) => renderHook(() => useMoveForm(options)).result

beforeEach(() => {
  requestMock.mockReset().mockResolvedValue({ problem: '' })
  closeMock.mockReset()
})

describe('useMoveForm', () => {
  it.each([
    ['in a repository', inside, true, ''],
    ['outside, with one repository', { ...outside, repositories: [web] }, true, web.key],
    ['outside, with several', outside, false, ''],
  ])('%s it starts ready: %s', (_, options, ready, repository) => {
    expect(formOf(options).current).toMatchObject({ ready, repository, name: '', problem: '' })
  })

  it('checks the trimmed name first and closes with what it checked', async () => {
    const form = formOf(inside)
    act(() => form.current.setName(' feat/login '))

    await act(() => form.current.confirm())

    const value = { name: 'feat/login', repository: '' }
    expect(requestMock).toHaveBeenCalledExactlyOnceWith('git.move-to-branch-check', value)
    expect(closeMock).toHaveBeenCalledExactlyOnceWith({ value })
  })

  it('confirms nothing until a repository is chosen', async () => {
    const form = formOf(outside)
    await act(() => form.current.confirm())
    expect(requestMock).not.toHaveBeenCalled()

    act(() => form.current.setRepository(app.key))
    await act(() => form.current.confirm())

    expect(closeMock).toHaveBeenCalledExactlyOnceWith({ value: { name: '', repository: app.key } })
  })

  it.each([
    ['a problem', () => Promise.resolve({ problem: 'Taken.' }), 'Taken.'],
    [
      'a failed check',
      () => Promise.reject(new Error('denied')),
      'Could not check the name. Try again.',
    ],
    ['no readable answer', () => Promise.resolve(null), 'Could not check the name. Try again.'],
  ])('stays open on %s until something is edited', async (_, answer, problem) => {
    requestMock.mockImplementation(answer)
    const form = formOf(inside)

    await act(() => form.current.confirm())

    expect(form.current).toMatchObject({ problem, ready: true })
    expect(closeMock).not.toHaveBeenCalled()
    act(() => form.current.setName('other'))
    expect(form.current.problem).toBe('')
  })
})
