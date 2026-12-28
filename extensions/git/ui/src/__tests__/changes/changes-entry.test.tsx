import { events, followTheme, panel, request } from '@crowbar/pane-sdk'
import { act, render, screen } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { listed } from '@/__tests__/__fixtures__/listed'
import { ChangesEntry } from '@/changes/changes-entry'

vi.mock('@crowbar/pane-sdk', () => ({
  request: vi.fn(),
  followTheme: vi.fn(() => () => {}),
  events: { on: vi.fn() },
  panel: { context: vi.fn(), onContextChange: vi.fn() },
}))

const STATUS = {
  branch: 'feature',
  parent: null,
  threads: {},
  merge: null,
  error: null,
}

const ANSWERS: Record<string, object> = {
  'git.status': STATUS,
  'git.diff': { files: [listed('a.ts', { additions: 2, deletions: 1 })], next: null },
  'git.viewed': { workspace: 'owner', marks: {}, next: null },
}

beforeEach(() => {
  vi.mocked(request).mockReset()
  vi.mocked(request).mockImplementation(async (action) => ANSWERS[action])
  vi.mocked(events.on).mockReturnValue(() => {})
  vi.mocked(panel.onContextChange).mockReturnValue(() => {})
  vi.mocked(panel.context).mockReturnValue({ folderId: 'f1' })
})

type Listener = (values: Record<string, unknown>) => void

interface Heard {
  push: Listener
}

function remember(heard: Heard, listener: Listener): () => void {
  heard.push = listener
  return () => {}
}

function client() {
  const heard: Heard = { push: () => {} }
  return {
    onTheme: () => () => {},
    onSettings: (listener: Listener) => remember(heard, listener),
    settings: (values: Record<string, unknown>) => heard.push(values),
  }
}

describe('ChangesEntry', () => {
  it('follows the theme and draws the panel', async () => {
    const shell = client()
    render(<ChangesEntry client={shell} />)
    expect(await screen.findByText('a.ts')).toBeTruthy()
    expect(followTheme).toHaveBeenCalledWith(shell)
  })

  it('tightens the counts when the compact badge setting arrives', async () => {
    const shell = client()
    render(<ChangesEntry client={shell} />)
    await screen.findByText('a.ts')
    expect(screen.getByText('+2').parentElement?.dataset.compact).toBe('false')

    act(() => shell.settings({ 'git.compactGitStatusBadges': true }))

    expect(screen.getByText('+2').parentElement?.dataset.compact).toBe('true')
  })
})
