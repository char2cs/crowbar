import { renderHook } from '@testing-library/react'
import { createRef } from 'react'
import { afterEach, beforeEach, describe, expect, it, onTestFinished } from 'vitest'
import { stubLayout } from '@/__tests__/__mocks__/stub-layout'
import { useFileExplorerVisibleRows } from '@/features/file-explorer/hooks/tree/use-file-explorer-visible-rows'
import { useFileTreeStore } from '@/features/file-explorer/stores/file-explorer-tree-store'
import type { FileEntry } from '@/features/file-system/types/file-entry'

const files: FileEntry[] = [
  { name: 'src', path: 'src', isDir: true, children: [{ name: 'a.ts', path: 'src/a.ts' }] },
  { name: 'README.md', path: 'README.md' },
]

beforeEach(() => {
  useFileTreeStore.setState({ expandedPathsByWorkspace: {}, selectedFiles: new Set() })
})

afterEach(() => useFileTreeStore.setState({ expandedPathsByWorkspace: {} }))

function mount(options: { expanded?: string[]; override?: Set<string> } = {}) {
  onTestFinished(stubLayout())
  useFileTreeStore.getState().setExpandedPaths('ws-1', new Set(options.expanded))
  const containerRef = createRef<HTMLDivElement>()
  Object.assign(containerRef, { current: document.createElement('div') })
  return renderHook(() =>
    useFileExplorerVisibleRows({
      wsId: 'ws-1',
      files,
      containerRef,
      expandedPathsOverride: options.override,
    }),
  )
}

describe('useFileExplorerVisibleRows', () => {
  it.each([
    { name: 'only the top level while collapsed', expanded: [], paths: ['src', 'README.md'] },
    {
      name: 'children of expanded folders',
      expanded: ['src'],
      paths: ['src', 'src/a.ts', 'README.md'],
    },
  ])('lists $name', ({ expanded, paths }) => {
    const { result } = mount({ expanded })

    expect(result.current.visibleRows.map((row) => row.file.path)).toEqual(paths)
  })

  it('lets an expansion override take precedence over the stored expansion', () => {
    const { result } = mount({ expanded: [], override: new Set(['src']) })

    expect(result.current.visibleRows.map((row) => row.file.path)).toContain('src/a.ts')
  })

  it('sizes the virtualizer to the visible row count', () => {
    const { result } = mount({ expanded: ['src'] })

    expect(result.current.rowVirtualizer.options.count).toBe(3)
  })
})
