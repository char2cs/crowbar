import { events, open, panel, request } from '@crowbar/pane-sdk'
import { act, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { listed } from '@/__tests__/__fixtures__/listed'
import { pointer } from '@/__tests__/__fixtures__/phone/pointer'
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
  uncommitted: 0,
  work: 'idle',
  working: null,
  error: null,
}

function status(overrides: object = {}) {
  return {
    branch: 'feature',
    parent: 'main',
    threads: {},
    merge: MERGE,
    error: null,
    ...overrides,
  }
}

interface Answers {
  status?: object
  files?: object
  viewed?: object
}

const FILES = [listed('src/a.ts', { additions: 2, deletions: 1 })]

function serve(answers: Answers = {}) {
  const { status: state = status(), files = { files: FILES, next: null } } = answers
  const { viewed = { workspace: 'owner', marks: {}, next: null } } = answers
  const byAction: Record<string, object> = {
    'git.status': state,
    'git.diff': files,
    'git.viewed': viewed,
  }
  requestMock.mockImplementation(async (action) => byAction[action])
}

function refuse(refused: string) {
  serve()
  const answer = requestMock.getMockImplementation()
  requestMock.mockImplementation(async (action, args) => {
    if (action === refused) throw new Error('boom')
    return answer?.(action, args)
  })
}

beforeEach(() => {
  requestMock.mockReset()
  vi.mocked(open).mockReset()
  vi.mocked(events.on).mockReturnValue(() => {})
  vi.mocked(panel.onContextChange).mockReturnValue(() => {})
  vi.mocked(panel.context).mockReturnValue({ threadId: 't1', folderId: 'f1' })
})

const NOW = 1_700_000_000_000

afterEach(() => void vi.useRealTimers())

describe('ChangesPanel', () => {
  it('shows the branch, the merge card, the count and the changed files of the pane thread', async () => {
    serve()
    render(<ChangesPanel compact={false} />)

    expect(await screen.findByText('feature')).toBeTruthy()
    expect(screen.getByText('Merge into main')).toBeTruthy()
    expect(await screen.findByText('Changed — 1 file')).toBeTruthy()
    expect(screen.getByText('a.ts')).toBeTruthy()
    expect(requestMock).toHaveBeenCalledWith('git.status', { workspace: 'f1' })
  })

  it('opens the review at the clicked file', async () => {
    vi.setSystemTime(NOW)
    serve()
    render(<ChangesPanel compact={false} />)
    fireEvent.click(await screen.findByText('a.ts'))
    expect(open).toHaveBeenCalledWith('review', revealParams('src/a.ts', NOW))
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
      () => serve({ status: status({ error: 'not a git repository' }) }),
      'not a git repository',
    ],
    ['the read fails', () => refuse('git.status'), 'The changes could not be read.'],
  ])('when %s it shows the reason', async (_name, arrange, reason) => {
    arrange()
    render(<ChangesPanel compact={false} />)
    expect(await screen.findByText(reason)).toBeTruthy()
    expect(screen.queryByText(/^Changed/)).toBeNull()
  })

  it('follows the active pane to another thread', async () => {
    serve()
    let push: (ctx: { threadId?: string; folderId?: string }) => void = () => {}
    vi.mocked(panel.onContextChange).mockImplementation((handler) => {
      push = handler
      return () => {}
    })
    render(<ChangesPanel compact={false} />)
    await screen.findByText('feature')

    serve({ status: status({ branch: 'other' }) })
    act(() => push({ threadId: 't2', folderId: 'f2' }))

    expect(await screen.findByText('other')).toBeTruthy()
    expect(requestMock).toHaveBeenCalledWith('git.status', { workspace: 'f2' })
  })

  it('has no merge card for a folder without one', async () => {
    serve({ status: status({ merge: null }) })
    render(<ChangesPanel compact={false} />)
    await screen.findByText('feature')
    expect(screen.queryByRole('region', { name: 'Merge' })).toBeNull()
  })

  it('counts what it has while more files are still to come', async () => {
    const first = { files: FILES, next: { path: 'b.ts', untracked: false } }
    serve({ files: first })
    const answer = requestMock.getMockImplementation()
    requestMock.mockImplementation((action, args) =>
      Object(args).from ? new Promise(() => undefined) : Promise.resolve(answer?.(action, args)),
    )
    render(<ChangesPanel compact={false} />)
    expect(await screen.findByText('Changed — 1+ files')).toBeTruthy()
  })

  it.each([
    { name: 'files', action: 'git.diff', said: 'Not all of the changed files could be loaded.' },
    {
      name: 'viewed marks',
      action: 'git.viewed',
      said: 'The files marked as viewed could not be loaded.',
    },
  ])('says when the $name could not be loaded, and tries again', async ({ action, said }) => {
    refuse(action)
    render(<ChangesPanel compact={false} />)
    expect(await screen.findByText(said)).toBeTruthy()

    serve()
    fireEvent.click(screen.getByRole('button', { name: 'Try again' }))

    await waitFor(() => expect(screen.queryByText(said)).toBeNull())
    expect(await screen.findByText('a.ts')).toBeTruthy()
  })

  it('ticks a file as viewed and stores it', async () => {
    serve()
    render(<ChangesPanel compact={false} />)
    const box = await screen.findByRole<HTMLInputElement>('checkbox', { name: 'Viewed src/a.ts' })

    fireEvent.click(box)

    expect(box.checked).toBe(true)
    expect(requestMock).toHaveBeenLastCalledWith('git.viewed', {
      workspace: 'f1',
      mark: [{ path: 'src/a.ts', signature: 'M||2|1' }],
    })
  })
})

describe('ChangesPanel under a finger', () => {
  it.each([
    ['a finger', true, 'Review changes'],
    ['a mouse', false, 'Changed — 1 file'],
  ])('draws its look for %s', async (_name, coarse, words) => {
    pointer(coarse)
    serve()
    render(<ChangesPanel compact={false} />)
    expect(await screen.findByText(words)).toBeTruthy()
    vi.restoreAllMocks()
  })

  it('has no repository to show under a finger either', () => {
    pointer(true)
    vi.mocked(panel.context).mockReturnValue({})
    render(<ChangesPanel compact={false} />)
    expect(screen.getByText('No repository open')).toBeTruthy()
    vi.restoreAllMocks()
  })
})
