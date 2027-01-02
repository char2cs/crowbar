import { open } from '@crowbar/pane-sdk'
import { fireEvent, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { listed } from '@/__tests__/__fixtures__/listed'
import { ChangedTree } from '@/changes/tree/changed-tree'
import type { ListedFile } from '@/listing/listed-file'
import { revealParams } from '@/review/session/reveal-params'

vi.mock('@crowbar/pane-sdk', () => ({ open: vi.fn() }))

const FILES = [
  listed('src/a.ts', { additions: 2, deletions: 1 }),
  listed('README.md', { status: 'added' }),
]

const A = { path: 'src/a.ts', signature: 'M||2|1' }

function show(marks: Record<string, string> = {}, files: readonly ListedFile[] = FILES) {
  const onView = vi.fn()
  render(
    <ChangedTree
      files={files}
      threads={{ 'src/a.ts': 7 }}
      marks={new Map(Object.entries(marks))}
      compact={false}
      onView={onView}
    />,
  )
  return onView
}

const NOW = 1_700_000_000_000

beforeEach(() => {
  vi.setSystemTime(NOW)
  vi.mocked(open).mockReset()
})

afterEach(() => void vi.useRealTimers())

describe('ChangedTree', () => {
  it('lists folders before files, with the open comments of a file', () => {
    show()
    const names = screen.getAllByTitle(/./).map((line) => line.getAttribute('title'))
    expect(names).toEqual(['src/a.ts', 'README.md'])
    expect(screen.getByText('7')).toBeTruthy()
  })

  it('clicking a file opens the review at its path', () => {
    show()
    fireEvent.click(screen.getByText('README.md'))
    expect(open).toHaveBeenCalledWith('review', revealParams('README.md', NOW))
  })

  it('folding a folder hides its files and unfolding brings them back', () => {
    show()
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
  ])('viewed marks %j tick the boxes %j', (marks, ticks) => {
    show(marks as Record<string, string>)
    const boxes = screen.getAllByRole<HTMLInputElement>('checkbox')
    expect(boxes.map((box) => box.checked)).toEqual(ticks)
  })

  it.each([
    { name: 'a file', box: 'Viewed src/a.ts', marks: {}, viewed: true },
    { name: 'a folder', box: 'Viewed src', marks: {}, viewed: true },
    { name: 'a viewed folder', box: 'Viewed src', marks: { 'src/a.ts': 'M||2|1' }, viewed: false },
  ])('ticking $name changes the files it stands for', ({ box, marks, viewed }) => {
    const onView = show(marks as Record<string, string>)
    fireEvent.click(screen.getByRole('checkbox', { name: box }))
    expect(onView).toHaveBeenCalledWith({ marks: [A], viewed })
  })

  it('draws only the rows on the screen of 100,000 changed files', () => {
    const files = Array.from({ length: 100_000 }, (_, at) => listed(`src/${at % 500}/f${at}.ts`))

    show({}, files)

    expect(screen.getAllByRole('checkbox').length).toBeLessThan(100)
    expect(screen.getByText('0/100000')).toBeTruthy()
  })
})
