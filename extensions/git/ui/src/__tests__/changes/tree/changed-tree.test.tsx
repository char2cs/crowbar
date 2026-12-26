import { open, request } from '@crowbar/pane-sdk'
import { fireEvent, render, screen } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { ChangedTree } from '@/changes/tree/changed-tree'
import type { ChangesStatus } from '@/changes/feed/changes-status'
import { revealParams } from '@/review/session/reveal-params'

vi.mock('@crowbar/pane-sdk', () => ({ open: vi.fn(), request: vi.fn() }))

const STATUS: ChangesStatus = {
  branch: 'feature',
  parent: 'main',
  files: [
    { path: 'src/a.ts', status: 'modified', added: 2, deleted: 1, signature: 'M||2|1' },
    { path: 'README.md', status: 'added', added: 1, deleted: 0, signature: 'A||1|0' },
  ],
  threads: {},
  merge: null,
  error: null,
}

function mount(viewed: Record<string, string> = {}) {
  const toggle = { mark: vi.fn(), unmark: vi.fn() }
  render(<ChangedTree status={STATUS} viewed={viewed} toggle={toggle} compact={false} />)
  return toggle
}

beforeEach(() => {
  vi.mocked(open).mockReset()
  vi.mocked(request).mockReset()
})

describe('ChangedTree', () => {
  it('lists folders before files', () => {
    mount()
    const names = screen.getAllByTitle(/./).map((line) => line.getAttribute('title'))
    expect(names).toEqual(['src/a.ts', 'README.md'])
  })

  it('clicking a file opens the review at its path and calls no action', () => {
    mount()
    fireEvent.click(screen.getByText('README.md'))
    expect(open).toHaveBeenCalledWith('review', revealParams('README.md'))
    expect(request).not.toHaveBeenCalled()
  })

  it('folding a folder hides its files and unfolding brings them back', () => {
    mount()
    fireEvent.click(screen.getByText('src'))
    expect(screen.queryByText('a.ts')).toBeNull()
    fireEvent.click(screen.getByText('src'))
    expect(screen.getByText('a.ts')).toBeTruthy()
  })

  it.each([
    [{}, [false, false, false]],
    [{ 'README.md': 'A||1|0' }, [false, false, true]],
    [{ 'src/a.ts': 'M||2|1' }, [true, true, false]],
    [{ 'src/a.ts': 'stale' }, [false, false, false]],
  ])('viewed marks %j tick the boxes %j', (viewed, ticks) => {
    mount(viewed)
    const boxes = screen.getAllByRole<HTMLInputElement>('checkbox')
    expect(boxes.map((box) => box.checked)).toEqual(ticks)
  })

  it('ticking a file marks it with its signature', () => {
    const toggle = mount()
    fireEvent.click(screen.getAllByRole('checkbox')[1])
    expect(toggle.mark).toHaveBeenCalledWith([{ path: 'src/a.ts', signature: 'M||2|1' }])
  })
})
