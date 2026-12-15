import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { DirectoryChevron } from '@/features/file-explorer/file-explorer/components/directory-chevron'

describe('DirectoryChevron', () => {
  it.each([
    { name: 'draws no caret for a file', isDir: false, isExpanded: false, caret: false },
    {
      name: 'draws a collapsed caret for a closed folder',
      isDir: true,
      isExpanded: false,
      caret: true,
    },
    {
      name: 'draws an open caret for an expanded folder',
      isDir: true,
      isExpanded: true,
      caret: true,
    },
  ])('$name', ({ isDir, isExpanded, caret }) => {
    render(<DirectoryChevron isDir={isDir} isExpanded={isExpanded} />)
    const drawn = screen.getByTestId('file-tree-chevron').querySelector('svg')
    expect(drawn !== null).toBe(caret)
  })

  it('tells an expanded folder from a closed one', () => {
    const { rerender } = render(<DirectoryChevron isDir isExpanded={false} />)
    const closed = screen
      .getByTestId('file-tree-chevron')
      .querySelector('svg')
      ?.getAttribute('class')
    rerender(<DirectoryChevron isDir isExpanded />)
    const open = screen.getByTestId('file-tree-chevron').querySelector('svg')?.getAttribute('class')
    expect(open).not.toBe(closed)
  })
})
