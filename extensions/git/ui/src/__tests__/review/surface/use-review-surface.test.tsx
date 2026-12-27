import { events, request } from '@crowbar/pane-sdk'
import { act, fireEvent, render, renderHook, screen } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { FakeViewer } from '@/__tests__/__fixtures__/fake-viewer'
import { listed } from '@/__tests__/__fixtures__/listed'
import type { ReviewCodeViewProps } from '@/review/code/review-code-view-props'
import { ScrollMemory } from '@/review/scroll/scroll-memory'
import { useReviewSurface } from '@/review/surface/use-review-surface'

vi.mock('@crowbar/pane-sdk', () => ({ request: vi.fn(), events: { on: vi.fn() } }))

const requestMock = vi.mocked(request)

const THREAD = {
  id: 't1',
  filePath: 'a.ts',
  lineNumber: 1,
  side: 'right',
  status: 'open',
  messages: [],
  createdAt: '',
}

const ANSWERS: Record<string, unknown> = {
  'git.review-list': [THREAD],
  'git.viewed': { workspace: 'w', marks: {}, next: null },
  'git.identity': null,
}

async function surface(props: Partial<ReviewCodeViewProps> = {}) {
  const viewer = new FakeViewer()
  const all = {
    wsId: 'ws-1',
    files: [listed('a.ts'), listed('b.ts')],
    complete: true,
    scrollMemory: new ScrollMemory(),
    ...props,
  }
  const hook = renderHook(
    (next: ReviewCodeViewProps) => {
      const found = useReviewSurface(next)
      found.patchWindow.handleRef(viewer.handle() as never)
      return found
    },
    { initialProps: all },
  )
  await act(async () => undefined)
  return { viewer, result: hook.result }
}

beforeEach(() => {
  vi.mocked(events.on).mockReturnValue(vi.fn())
  requestMock.mockReset()
  requestMock.mockImplementation(async (action) => {
    if (action in ANSWERS) return ANSWERS[action]
    throw new Error('no diff')
  })
})

describe('useReviewSurface', () => {
  it('gives every file with its comments to the viewer', async () => {
    const { viewer } = await surface()
    expect(viewer.items.map((item) => [item.id, item.annotations?.length])).toEqual([
      ['a.ts', 1],
      ['b.ts', 0],
    ])
  })

  it.each([
    { diffStyle: undefined, expected: 'split' },
    { diffStyle: 'unified', expected: 'unified' },
  ] as const)('uses the $expected layout for $diffStyle', async ({ diffStyle, expected }) => {
    const { result } = await surface({ diffStyle })
    expect(result.current.options.diffStyle).toBe(expected)
  })

  it('heads each file with its controls', async () => {
    const { viewer, result } = await surface()
    const [item] = viewer.items
    render(<>{result.current.renderHeader(item)}</>)
    expect(screen.getByText('Could not load this diff')).toBeTruthy()

    fireEvent.click(screen.getByRole('checkbox', { name: 'Viewed' }))
    await act(async () => undefined)
    fireEvent.click(screen.getByRole('button', { name: '1 comment' }))

    expect(viewer.getItem('a.ts')?.collapsed).toBe(true)
    expect(viewer.scrollTo).toHaveBeenLastCalledWith({ type: 'item', id: 'a.ts', align: 'start' })
  })

  it('heads nothing that is no longer listed', async () => {
    const { result } = await surface()
    expect(result.current.renderHeader({ id: 'gone.ts', type: 'diff' } as never)).toBeNull()
  })
})
