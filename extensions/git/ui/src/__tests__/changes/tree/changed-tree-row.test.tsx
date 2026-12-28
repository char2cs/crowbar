import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { listed } from '@/__tests__/__fixtures__/listed'
import { ChangedTreeRow } from '@/changes/tree/changed-tree-row'
import type { ChangeRow } from '@/changes/tree/node/change-row'

const FILE: ChangeRow = {
  kind: 'file',
  path: 'src/a.ts',
  depth: 1,
  entry: { label: 'a.ts', file: listed('src/a.ts') },
}

const FOLDER: ChangeRow = {
  kind: 'folder',
  path: 'src',
  depth: 0,
  folder: { path: 'src', label: 'src', folders: [], files: [], total: 1 },
  expanded: true,
}

function show(row: ChangeRow) {
  const handlers = { onToggle: vi.fn(), onOpen: vi.fn(), onFold: vi.fn() }
  const { container } = render(
    <ChangedTreeRow row={row} viewed={0} total={1} threads={0} compact={false} {...handlers} />,
  )
  return { container, handlers }
}

describe('ChangedTreeRow', () => {
  it.each([
    ['a file', FILE, 'a.ts', 'onOpen', 'src/a.ts'],
    ['a folder', FOLDER, 'src', 'onFold', 'src'],
  ] as const)(
    '%s opens or folds by its path, and carries a viewed box',
    (_n, row, name, call, path) => {
      const { handlers } = show(row)

      fireEvent.click(screen.getByText(name))
      expect(handlers[call]).toHaveBeenCalledWith(path)

      fireEvent.click(screen.getByRole('checkbox'))
      expect(handlers.onToggle).toHaveBeenCalledWith(row)
    },
  )

  it.each([0, 1, 3])('insets a row %i folders deep and guides each level', (depth) => {
    const { container } = show({ ...FILE, depth })

    expect((container.firstElementChild as HTMLElement).style.paddingLeft).toBe(
      `${6 + depth * 14}px`,
    )
    expect(container.querySelectorAll('[data-guide]')).toHaveLength(depth)
  })
})
