import { events, request } from '@crowbar/pane-sdk'
import { renderHook, waitFor } from '@testing-library/react'
import { beforeEach, expect, it, vi } from 'vitest'
import { useReviewSubject } from '@/review/pane/title/use-review-subject'

vi.mock('@crowbar/pane-sdk', () => ({ request: vi.fn(), events: { on: vi.fn() } }))

beforeEach(() => {
  vi.mocked(events.on).mockReturnValue(vi.fn())
})

it('is empty until git answers', async () => {
  vi.mocked(request).mockResolvedValue({
    title: 'Fix the tax',
    branch: 'feature/tax',
    parent: null,
  })
  const { result } = renderHook(() => useReviewSubject('t1'))

  expect(result.current).toEqual({ title: '', branch: '', parent: null })
  await waitFor(() => expect(result.current.title).toBe('Fix the tax'))
  expect(request).toHaveBeenCalledWith('git.status', { workspace: 't1' })
})
