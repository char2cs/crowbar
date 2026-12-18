import { fireEvent, render, renderHook, screen, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { useReviewThreadActions } from '@/review/thread/input/use-review-thread-actions'
import { useReviewThreads } from '@/review/thread/feed/use-review-threads'
import { useReviewAnnotations } from '@/review/annotation/use-review-annotations'
import type { ReviewThread } from '@/review/thread/model/review-thread'

vi.mock('@/review/thread/feed/use-review-threads', () => ({ useReviewThreads: vi.fn() }))
vi.mock('@/review/thread/input/use-review-thread-actions', () => ({ useReviewThreadActions: vi.fn() }))

const THREAD: ReviewThread = {
  id: 't1',
  filePath: 'a.ts',
  lineNumber: 4,
  startLine: 4,
  endLine: 4,
  side: 'new',
  isResolved: false,
  messages: [
    {
      id: 'm1',
      author: 'ada',
      isAgent: false,
      body: 'existing',
      createdAt: '2026-01-01T00:00:00Z',
    },
  ],
}

function setup() {
  const postThread = vi.fn().mockResolvedValue(true)
  vi.mocked(useReviewThreads).mockReturnValue([THREAD])
  vi.mocked(useReviewThreadActions).mockReturnValue({
    identity: null,
    clearError: vi.fn(),
    postThread,
    reply: vi.fn(),
    resolve: vi.fn(),
    reopen: vi.fn(),
    edit: vi.fn(),
    removeMessage: vi.fn(),
    removeThread: vi.fn(),
  } as never)
  return { postThread, hook: renderHook(() => useReviewAnnotations({ wsId: 'ws-1' })) }
}

function startComment(hook: ReturnType<typeof setup>['hook']): void {
  const button = hook.result.current.renderGutterUtility(
    () => ({ lineNumber: 9, side: 'additions' }),
    { id: 'a.ts' } as never,
  )
  render(<>{button}</>)
  fireEvent.click(screen.getByRole('button', { name: 'Comment on a line in a.ts' }))
}

beforeEach(() => {
  vi.mocked(useReviewThreads).mockReset()
  vi.mocked(useReviewThreadActions).mockReset()
})

describe('useReviewAnnotations', () => {
  it('annotates the files with their threads and renders a thread', () => {
    const { hook } = setup()

    const [annotation] = hook.result.current.annotationsByPath.get('a.ts') ?? []
    render(<>{hook.result.current.renderAnnotation(annotation)}</>)

    expect(hook.result.current.threadCounts).toEqual({ 'a.ts': 1 })
    expect(screen.getByText('existing')).toBeTruthy()
  })

  it('drafts a comment from the gutter button and posts it', async () => {
    const { hook, postThread } = setup()

    startComment(hook)
    const draft = hook.result.current.annotationsByPath.get('a.ts')?.at(-1)
    render(<>{hook.result.current.renderAnnotation(draft as never)}</>)
    fireEvent.change(screen.getByRole('textbox'), { target: { value: 'new remark' } })
    fireEvent.click(screen.getByRole('button', { name: 'Comment' }))

    await waitFor(() =>
      expect(postThread).toHaveBeenCalledWith(
        expect.objectContaining({ filePath: 'a.ts', line: 9, side: 'new', body: 'new remark' }),
      ),
    )
    await waitFor(() => expect(hook.result.current.annotationsByPath.get('a.ts')).toHaveLength(1))
  })
})
