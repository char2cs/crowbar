import { fireEvent, render, renderHook, screen } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { ScrollMemory } from '@/review/components/diff/scroll-memory'
import { useReviewAnnotations } from '@/review/components/diff/use-review-annotations'
import { useReviewPatchWindow } from '@/review/components/diff/use-review-patch-window'
import { useReviewSurface } from '@/review/components/diff/use-review-surface'
import { useReviewSurfaceModel } from '@/review/components/diff/use-review-surface-model'

vi.mock('@/review/components/diff/use-review-annotations', () => ({
  useReviewAnnotations: vi.fn(),
}))
vi.mock('@/review/components/diff/use-review-patch-window', () => ({
  useReviewPatchWindow: vi.fn(),
}))
vi.mock('@/review/components/diff/use-review-surface-model', () => ({
  useReviewSurfaceModel: vi.fn(),
}))

const THREAD = { id: 't1' }

function wire() {
  const toggleViewed = vi.fn()
  const revealThread = vi.fn()
  vi.mocked(useReviewSurfaceModel).mockReturnValue({
    binaries: [],
    viewedPaths: new Set(['b.ts']),
    placeholders: new Map([
      ['a.ts', { unifiedLineCount: 3 } as never],
      ['b.ts', { unifiedLineCount: 4 } as never],
    ]),
    toggleViewed,
  })
  vi.mocked(useReviewAnnotations).mockReturnValue({
    annotationsByPath: new Map(),
    threadCounts: { 'a.ts': 2 },
    threadsFor: () => [THREAD as never],
  } as never)
  vi.mocked(useReviewPatchWindow).mockReturnValue({
    patchStates: { 'a.ts': 'failed' },
    expandTruncated: vi.fn(),
    retryPatch: vi.fn(),
    revealThread,
    handleRef: vi.fn(),
    runWindow: vi.fn(),
  })
  return { toggleViewed, revealThread }
}

function surface(props: Partial<Parameters<typeof useReviewSurface>[0]> = {}) {
  return renderHook(() =>
    useReviewSurface({
      wsId: 'ws-1',
      files: [],
      outline: [],
      scrollMemory: new ScrollMemory(),
      ...props,
    }),
  )
}

beforeEach(() => {
  vi.mocked(useReviewSurfaceModel).mockReset()
  vi.mocked(useReviewAnnotations).mockReset()
  vi.mocked(useReviewPatchWindow).mockReset()
})

describe('useReviewSurface', () => {
  it('builds one viewer item per file and drives the patch window for the active branch', () => {
    wire()

    const { result } = surface()

    expect(result.current.items.map((item) => [item.id, item.collapsed])).toEqual([
      ['a.ts', false],
      ['b.ts', true],
    ])
    expect(vi.mocked(useReviewPatchWindow).mock.calls[0][0]).toMatchObject({
      scope: { wsId: 'ws-1', commit: undefined },
      active: true,
      paths: ['a.ts', 'b.ts'],
    })
  })

  it.each([
    { diffStyle: undefined, expected: 'split' },
    { diffStyle: 'unified', expected: 'unified' },
  ] as const)('uses the $expected layout for $diffStyle', ({ diffStyle, expected }) => {
    wire()

    const { result } = surface({ diffStyle })

    expect(result.current.options.diffStyle).toBe(expected)
  })

  it('renders per-file header controls wired to the model and the patch window', () => {
    const { toggleViewed, revealThread } = wire()
    const { result } = surface()

    render(<>{result.current.renderHeaderMetadata({ id: 'a.ts' } as never)}</>)
    fireEvent.click(screen.getByRole('checkbox', { name: 'Viewed' }))
    fireEvent.click(screen.getByRole('button', { name: '2 comments' }))

    expect(toggleViewed).toHaveBeenCalledWith({ path: 'a.ts', viewed: true })
    expect(revealThread).toHaveBeenCalledWith(THREAD)
    expect(screen.getByText('Could not load this diff', { exact: false })).toBeTruthy()
  })
})
