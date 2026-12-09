import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { FileHeaderMeta } from '@/review/components/diff/file-header-meta'

describe('FileHeaderMeta', () => {
  it('combines the viewed toggle, the thread count and the patch notice for one file', () => {
    const handlers = {
      onToggleViewed: vi.fn(),
      onRevealThread: vi.fn(),
      onExpand: vi.fn(),
      onRetry: vi.fn(),
    }
    render(
      <FileHeaderMeta path="a.ts" viewed={false} threadCount={2} state="failed" {...handlers} />,
    )

    fireEvent.click(screen.getByRole('checkbox', { name: 'Viewed' }))
    fireEvent.click(screen.getByRole('button', { name: '2 comments' }))
    fireEvent.click(screen.getByRole('button', { name: 'Retry' }))

    expect(handlers.onToggleViewed).toHaveBeenCalledWith({ path: 'a.ts', viewed: true })
    expect(handlers.onRevealThread).toHaveBeenCalledWith('a.ts')
    expect(handlers.onRetry).toHaveBeenCalledWith('a.ts')
  })
})
