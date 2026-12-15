import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { FileExplorerStickyAncestors } from '@/features/file-explorer/file-explorer/components/file-explorer-sticky-ancestors'
import type { VisibleFileTreeRow } from '@/features/file-explorer/lib/visible-file-tree-rows'

const ancestors: VisibleFileTreeRow[] = [
  { file: { name: 'src', path: '/r/src', isDir: true }, depth: 0, isExpanded: true },
  {
    file: { name: 'lib', path: '/r/src/lib', isDir: true },
    depth: 1,
    isExpanded: true,
    displayName: 'lib/deep',
  },
]

describe('FileExplorerStickyAncestors', () => {
  it('stacks the ancestor folders, naming compacted ones by their display name', () => {
    const { container } = render(
      <FileExplorerStickyAncestors
        ancestors={ancestors}
        style={{}}
        containerInset={4}
        indentSize={14}
        rowHeight={24}
      />,
    )
    expect(screen.getByText('src')).toBeInTheDocument()
    expect(screen.getByText('lib/deep')).toBeInTheDocument()
    const paths = [...container.querySelectorAll('[data-path]')].map((el) =>
      el.getAttribute('data-path'),
    )
    expect(paths).toEqual(['/r/src', '/r/src/lib'])
  })

  it('nests deeper ancestors further in', () => {
    const { container } = render(
      <FileExplorerStickyAncestors
        ancestors={ancestors}
        style={{}}
        containerInset={4}
        indentSize={14}
        rowHeight={24}
      />,
    )
    const [shallow, deep] = [...container.querySelectorAll<HTMLElement>('[data-path]')]
    expect(parseFloat(deep.style.paddingLeft)).toBeGreaterThan(
      parseFloat(shallow.style.paddingLeft),
    )
  })
})
