import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { ChangedTreeRow } from '@/changes/tree/changed-tree-row'
import type { ChangeRow } from '@/changes/tree/node/change-row'

const FILE: ChangeRow = {
  kind: 'file',
  file: { path: 'src/a.ts', status: 'added', added: 1, deleted: 0, signature: 's' },
  name: 'a.ts',
  depth: 1,
  threads: 0,
  viewed: false,
}

const FOLDER: ChangeRow = {
  kind: 'folder',
  path: 'src',
  label: 'src',
  depth: 0,
  expanded: true,
  marks: [{ path: 'src/a.ts', signature: 's' }],
  viewed: 0,
}

describe('ChangedTreeRow', () => {
  it.each([
    ['a file', FILE, 'a.ts', 'onOpen', 'src/a.ts'],
    ['a folder', FOLDER, 'src', 'onFold', 'src'],
  ] as const)(
    '%s opens or folds by its path, and carries a viewed box',
    (_n, row, name, call, path) => {
      const handlers = { onOpen: vi.fn(), onFold: vi.fn() }
      const toggle = { mark: vi.fn(), unmark: vi.fn() }
      render(<ChangedTreeRow row={row} compact={false} toggle={toggle} {...handlers} />)

      fireEvent.click(screen.getByText(name))
      expect(handlers[call]).toHaveBeenCalledWith(path)

      fireEvent.click(screen.getByRole('checkbox'))
      expect(toggle.mark).toHaveBeenCalledTimes(1)
    },
  )

  it.each([0, 1, 3])('insets a row %i folders deep and guides each level', (depth) => {
    const { container } = render(
      <ChangedTreeRow
        row={{ ...FILE, depth }}
        compact={false}
        toggle={{ mark: vi.fn(), unmark: vi.fn() }}
        onOpen={vi.fn()}
        onFold={vi.fn()}
      />,
    )

    expect((container.firstElementChild as HTMLElement).style.paddingLeft).toBe(
      `${6 + depth * 14}px`,
    )
    expect(container.querySelectorAll('[data-guide]')).toHaveLength(depth)
  })
})
