import { act, render, screen } from '@testing-library/react'
import { StrictMode } from 'react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { pageFromHash } from '@/route'

vi.mock('@/review/pane/branch-review-pane', () => ({
  BranchReviewPane: (props: { wsId: string; view: string }) => (
    <p>
      {props.wsId} {props.view}
    </p>
  ),
}))

interface SentFrame {
  kind: string
  id?: number
  method?: string
  params?: unknown
  state?: unknown
}

const sent: SentFrame[] = []
const channel = {
  onmessage: null as ((text: string) => void) | null,
  onRegister: () => undefined as void,
  post(text: string) {
    const frame = JSON.parse(text) as SentFrame
    sent.push(frame)
    if (frame.kind === 'pane.register') channel.onRegister()
  },
}
Object.assign(window, { crowbar: channel })

function mountFrame(params: Record<string, string>, state?: unknown) {
  channel.onmessage?.(
    JSON.stringify({ kind: 'lifecycle', event: 'mount', paneId: 'p1', params, state }),
  )
}

function answer(method: string, result: unknown) {
  for (const frame of sent.filter((asked) => asked.method === method)) {
    channel.onmessage?.(JSON.stringify({ sdk: 1, kind: 'response', id: frame.id, result }))
  }
}

const open = (hash: string) => render(<StrictMode>{pageFromHash(hash)}</StrictMode>)
const ofKind = (kind: string) => sent.filter((frame) => frame.kind === kind)

beforeEach(() => {
  sent.length = 0
  channel.onRegister = () => undefined
})

describe('a git page', () => {
  it.each([['#changes'], ['#review'], ['#discard'], ['#remove-repo']])(
    'registers %s exactly once',
    (hash) => {
      open(hash)

      expect(ofKind('pane.register')).toHaveLength(1)
    },
  )

  it.each([
    ['#discard', { dropBranch: false }],
    ['#remove-repo', {}],
  ])('asks nothing on %s until the shell has mounted it', async (hash, params) => {
    open(hash)
    expect(ofKind('request')).toEqual([])
    expect(screen.queryByRole('button')).toBeNull()

    act(() => mountFrame({ folder: 'f-1' }))
    if (hash === '#remove-repo') {
      act(() => answer('git.folder-label', 'billing'))
      await screen.findByText('Repository “billing”')
      act(() => screen.getByText('Delete repository').click())
    }

    expect(ofKind('request')).toContainEqual(
      expect.objectContaining({ method: 'git.work-at-risk', params }),
    )
  })

  it.each([['#discard'], ['#remove-repo']])(
    'does not miss a mount that answers %s registering at once',
    (hash) => {
      channel.onRegister = () => mountFrame({ folder: 'f-1' })

      open(hash)

      expect(screen.getByText('Cancel')).toBeTruthy()
    },
  )

  it.each([['#discard'], ['#remove-repo']])(
    'paints %s with a theme that follows the mount at once',
    (hash) => {
      open(hash)

      act(() => {
        mountFrame({ folder: 'f-1' })
        channel.onmessage?.(JSON.stringify({ kind: 'theme', tokens: { surface: '#123456' } }))
      })

      expect(document.documentElement.style.getPropertyValue('--surface')).toBe('#123456')
    },
  )

  it('restores the saved review without first saving the default over it', () => {
    channel.onRegister = () => mountFrame({ threadId: 'ws-1' }, { view: 'files' })

    open('#review')

    expect(screen.getByText('ws-1 files')).toBeTruthy()
    const saved = ofKind('pane.setState').map((frame) => frame.state)
    expect(saved.length).toBeGreaterThan(0)
    expect(saved).toEqual(saved.map(() => ({ view: 'files', diffStyle: 'split' })))
  })
})
