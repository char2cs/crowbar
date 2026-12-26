import { events, open, panel, request } from '@crowbar/pane-sdk'
import { act, fireEvent, render, screen } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { revealParams } from '@/review/session/reveal-params'
import { ChangesPanel } from '@/changes/panel/changes-panel'

vi.mock('@crowbar/pane-sdk', () => ({
  request: vi.fn(),
  open: vi.fn(),
  events: { on: vi.fn() },
  panel: { context: vi.fn(), onContextChange: vi.fn() },
}))

const requestMock = vi.mocked(request)

const MERGE = {
  parent: 'main',
  merged: false,
  strategy: 'merge',
  blocked: null,
  uncommitted: [],
  work: 'idle',
  working: null,
  error: null,
}

function status(overrides: object = {}) {
  return {
    branch: 'feature',
    parent: 'main',
    files: [{ path: 'src/a.ts', status: 'modified', added: 2, deleted: 1, signature: 'M||2|1' }],
    threads: {},
    merge: MERGE,
    error: null,
    ...overrides,
  }
}

function serve(answer: object) {
  requestMock.mockImplementation(async (action) => (action === 'git.status' ? answer : null))
}

beforeEach(() => {
  requestMock.mockReset()
  vi.mocked(open).mockReset()
  vi.mocked(events.on).mockReturnValue(() => {})
  vi.mocked(panel.onContextChange).mockReturnValue(() => {})
  vi.mocked(panel.context).mockReturnValue({ threadId: 't1', folderId: 'f1' })
})

describe('ChangesPanel', () => {
  it('shows the branch, the merge card, the count and the changed files of the pane thread', async () => {
    serve(status())
    render(<ChangesPanel compact={false} />)

    expect(await screen.findByText('feature')).toBeTruthy()
    expect(screen.getByText('Merge into main')).toBeTruthy()
    expect(screen.getByText('Changed — 1 file')).toBeTruthy()
    expect(screen.getByText('a.ts')).toBeTruthy()
    expect(requestMock).toHaveBeenCalledWith('git.status', { workspace: 'f1' })
  })

  it('opens the review at the clicked file', async () => {
    serve(status())
    render(<ChangesPanel compact={false} />)
    fireEvent.click(await screen.findByText('a.ts'))
    expect(open).toHaveBeenCalledWith('review', revealParams('src/a.ts'))
  })

  it('says so when no repository is open', () => {
    vi.mocked(panel.context).mockReturnValue({})
    render(<ChangesPanel compact={false} />)
    expect(screen.getByText('No repository open')).toBeTruthy()
    expect(requestMock).not.toHaveBeenCalled()
  })

  it.each([
    [
      'git cannot read the workspace',
      () => serve(status({ error: 'not a git repository' })),
      'not a git repository',
    ],
    [
      'the read fails',
      () => requestMock.mockRejectedValue(new Error('boom')),
      'The changes could not be read.',
    ],
  ])('when %s it shows the reason', async (_name, arrange, reason) => {
    arrange()
    render(<ChangesPanel compact={false} />)
    expect(await screen.findByText(reason)).toBeTruthy()
    expect(screen.queryByText(/^Changed/)).toBeNull()
  })

  it('follows the active pane to another thread', async () => {
    serve(status())
    let push: (ctx: { threadId?: string; folderId?: string }) => void = () => {}
    vi.mocked(panel.onContextChange).mockImplementation((handler) => {
      push = handler
      return () => {}
    })
    render(<ChangesPanel compact={false} />)
    await screen.findByText('feature')

    serve(status({ branch: 'other' }))
    act(() => push({ threadId: 't2', folderId: 'f2' }))

    expect(await screen.findByText('other')).toBeTruthy()
    expect(requestMock).toHaveBeenCalledWith('git.status', { workspace: 'f2' })
  })

  it('has no merge card for a folder without one', async () => {
    serve(status({ merge: null }))
    render(<ChangesPanel compact={false} />)
    await screen.findByText('feature')
    expect(screen.queryByRole('region', { name: 'Merge' })).toBeNull()
  })
})
