import { events, open, request } from '@crowbar/pane-sdk'
import { fireEvent, render, screen } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { listed } from '@/__tests__/__fixtures__/listed'
import { PhonePage } from '@/changes/phone/phone-page'

vi.mock('@crowbar/pane-sdk', () => ({ request: vi.fn(), open: vi.fn(), events: { on: vi.fn() } }))

const requestMock = vi.mocked(request)

const STATUS = { branch: 'feature', parent: 'main', threads: {}, merge: null, error: null }

const FILES = { files: [listed('a.ts', { additions: 2, deletions: 1 })], next: null }

const MARKS = { workspace: 'f1', marks: {}, next: null }

type Answer = () => Promise<unknown>

function serve(diff: Answer = async () => FILES, viewed: Answer = async () => MARKS) {
  requestMock.mockImplementation((action) => (action === 'git.diff' ? diff() : viewed()))
}

beforeEach(() => {
  requestMock.mockReset()
  vi.mocked(open).mockReset()
  vi.mocked(events.on).mockReturnValue(() => {})
})

function show() {
  render(
    <PhonePage folderId="f1" status={STATUS} ticks={null}>
      <p>rows below</p>
    </PhonePage>,
  )
}

describe('PhonePage', () => {
  it('stands the branch, the files, Review and the rows under each other', async () => {
    serve()
    show()
    await screen.findByText('a.ts')
    const page = document.querySelector('.ph')?.textContent
    expect(page).toBe('feature+2−1a.ts+2−1Review changesrows below')
  })

  it('opens Review from the button', async () => {
    serve()
    show()
    fireEvent.click(await screen.findByRole('button', { name: 'Review changes' }))
    expect(open).toHaveBeenCalledWith('review', {})
  })

  it.each([
    ['the files are read', () => new Promise(() => {}), 'Loading changes…'],
    ['more files are to come', undefined, 'Loading more files…'],
    ['nothing changed', async () => ({ files: [], next: null }), 'No changed files.'],
  ])('says so when %s', async (_name, diff, words) => {
    let asked = 0
    const first = { ...FILES, next: { path: 'b.ts', untracked: false } }
    serve(diff ?? (() => (asked++ === 0 ? Promise.resolve(first) : new Promise(() => {}))))
    show()
    expect(await screen.findByText(words)).toBeTruthy()
  })

  it.each([
    ['files', 'Not all of the changed files could be loaded.', true],
    ['viewed files', 'The files marked as viewed could not be loaded.', false],
  ])('offers to read the %s again', async (_name, words, filesFail) => {
    const broken = async () => {
      throw new Error('boom')
    }
    serve(filesFail ? broken : undefined, filesFail ? undefined : broken)
    show()
    expect(await screen.findByText(words)).toBeTruthy()

    serve()
    fireEvent.click(screen.getByRole('button', { name: 'Try again' }))
    expect(await screen.findByText('a.ts')).toBeTruthy()
    await vi.waitFor(() => expect(screen.queryByText(words)).toBeNull())
  })
})
