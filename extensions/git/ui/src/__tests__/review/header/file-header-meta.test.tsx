import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { FileHeaderMeta } from '@/review/header/file-header-meta'

const quiet = {
  path: 'run.sh',
  viewed: false,
  threadCount: 0,
  state: undefined,
  onToggleViewed: () => {},
  onRevealThread: () => {},
  onExpand: () => {},
  onRetry: () => {},
}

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

  it.each([
    ['100644', '100755', 'Mode changed from regular file (100644) to executable file (100755)'],
    ['100755', '120000', 'Mode changed from executable file (100755) to symbolic link (120000)'],
    ['160000', '040000', 'Mode changed from submodule (160000) to 040000'],
  ])('says in words that %s became %s', (prevMode, mode, words) => {
    render(<FileHeaderMeta {...quiet} prevMode={prevMode} mode={mode} />)
    expect(screen.getByText(words)).toBeTruthy()
  })

  it.each([
    [undefined, '100644'],
    ['100644', '100644'],
    [undefined, undefined],
  ])('says nothing of a mode that did not change from %s to %s', (prevMode, mode) => {
    render(<FileHeaderMeta {...quiet} prevMode={prevMode} mode={mode} />)
    expect(screen.queryByText(/Mode changed/)).toBeNull()
  })
})
