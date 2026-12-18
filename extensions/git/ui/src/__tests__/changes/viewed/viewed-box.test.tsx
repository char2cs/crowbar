import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { ViewedBox } from '@/changes/viewed/viewed-box'
import type { ChangeRow } from '@/changes/tree/model/change-row'

const FILE: ChangeRow = {
  kind: 'file',
  file: { path: 'src/a.ts', status: 'added', added: 1, deleted: 0, signature: 'A||1|0' },
  name: 'a.ts',
  depth: 1,
  threads: 0,
  viewed: false,
}

const FILE_MARKS = [{ path: 'src/a.ts', signature: 'A||1|0' }]

const FOLDER_MARKS = [
  { path: 'src/a.ts', signature: 'A||1|0' },
  { path: 'src/b.ts', signature: 'M||2|1' },
]

function folder(viewed: number): ChangeRow {
  return {
    kind: 'folder',
    path: 'src',
    label: 'src',
    depth: 0,
    expanded: true,
    marks: FOLDER_MARKS,
    viewed,
  }
}

function toggle() {
  return { mark: vi.fn(), unmark: vi.fn() }
}

describe('ViewedBox', () => {
  it.each([
    ['an unviewed file', FILE, { checked: false, mixed: false }],
    ['a folder partly viewed', folder(1), { checked: false, mixed: true }],
    ['a folder all viewed', folder(2), { checked: true, mixed: false }],
  ])('draws %s', (_name, row, pose) => {
    render(<ViewedBox row={row} toggle={toggle()} />)
    const box = screen.getByRole<HTMLInputElement>('checkbox')
    expect(box.checked).toBe(pose.checked)
    expect(box.indeterminate).toBe(pose.mixed)
  })

  it.each([
    ['ticking a file marks it with its signature', FILE, 'mark', FILE_MARKS],
    ['ticking a folder marks every file under it', folder(0), 'mark', FOLDER_MARKS],
    ['unticking a folder clears every file under it', folder(2), 'unmark', FOLDER_MARKS],
  ] as const)('%s', (_name, row, call, marks) => {
    const handlers = toggle()
    render(<ViewedBox row={row} toggle={handlers} />)
    fireEvent.click(screen.getByRole('checkbox'))
    expect(handlers[call]).toHaveBeenCalledWith(marks)
  })
})
