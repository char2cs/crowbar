import { events, request } from '@crowbar/pane-sdk'
import { act, fireEvent, render, screen } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { listed } from '@/__tests__/__fixtures__/listed'
import { BOX } from '@/__tests__/__fixtures__/phone/merge-card-state'
import { PhoneChanges } from '@/changes/phone/phone-changes'

vi.mock('@crowbar/pane-sdk', () => ({ request: vi.fn(), open: vi.fn(), events: { on: vi.fn() } }))

const requestMock = vi.mocked(request)

const STATUS = { branch: 'main', parent: null, threads: {}, merge: null, error: null }

function serve(status: () => object) {
  requestMock.mockImplementation(async (action) => {
    if (action === 'git.status') return status()
    if (action === 'git.viewed') return { workspace: 'f1', marks: {}, next: null }
    return { files: [listed('a.ts')], next: null }
  })
}

beforeEach(() => {
  requestMock.mockReset()
  vi.mocked(events.on).mockReturnValue(() => {})
})

describe('PhoneChanges', () => {
  it('says that it is loading', () => {
    requestMock.mockReturnValue(new Promise(() => {}))
    render(<PhoneChanges folderId="f1" />)
    expect(screen.getByText('Loading changes…')).toBeTruthy()
  })

  it.each([
    [
      'the read fails',
      () => {
        throw new Error('boom')
      },
      'The changes could not be read.',
    ],
    [
      'git cannot read the folder',
      () => ({ ...STATUS, error: 'not a git repository' }),
      'not a git repository',
    ],
  ])('when %s says why and tries again', async (_name, status, words) => {
    serve(status)
    render(<PhoneChanges folderId="f1" />)
    expect(await screen.findByText(words)).toBeTruthy()

    serve(() => STATUS)
    fireEvent.click(screen.getByRole('button', { name: 'Try again' }))
    expect(await screen.findByText('a.ts')).toBeTruthy()
    expect(screen.queryByText(words)).toBeNull()
  })

  it('has no rows to commit or merge on a folder that merges nowhere', async () => {
    serve(() => STATUS)
    render(<PhoneChanges folderId="f1" />)
    await screen.findByText('a.ts')
    expect(screen.queryByRole('button', { name: /Commit|Merge/ })).toBeNull()
  })

  it('has them on a folder that has a parent', async () => {
    serve(() => ({ ...STATUS, branch: 'feature', parent: 'main', merge: BOX }))
    render(<PhoneChanges folderId="f1" />)
    expect(await screen.findByRole('button', { name: 'Merge into main' })).toBeTruthy()
    expect(screen.getByRole('button', { name: 'Commit' })).toBeTruthy()
  })

  function cut() {
    const heard: (() => void)[] = []
    vi.mocked(events.on).mockImplementation((name, handler) => {
      if (name === 'computer.back') heard.push(() => handler(null))
      return () => {}
    })
    requestMock.mockRejectedValue(Object.assign(new Error('down'), { code: 'Unavailable' }))
    return () => act(() => heard.forEach((back) => back()))
  }

  it('says that the computer cannot be reached, not that git failed', async () => {
    cut()
    render(<PhoneChanges folderId="f1" />)
    expect(await screen.findByText('Your computer can’t be reached.')).toBeTruthy()
    expect(screen.queryByText(/git|changes could not/i)).toBeNull()
  })

  it('loads by itself when the computer is back', async () => {
    const back = cut()
    render(<PhoneChanges folderId="f1" />)
    await screen.findByRole('button', { name: 'Try again' })

    serve(() => STATUS)
    back()
    expect(await screen.findByText('a.ts')).toBeTruthy()
    expect(screen.queryByRole('button', { name: 'Try again' })).toBeNull()
  })
})
