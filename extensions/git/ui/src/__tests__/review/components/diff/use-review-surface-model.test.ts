import { renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { useReviewViewed } from '@/review/hooks/use-review-viewed'
import { useReviewSurfaceModel } from '@/review/components/diff/use-review-surface-model'
import type { GitDiff } from '@/review/types/git-diff'

vi.mock('@/review/hooks/use-review-viewed', () => ({ useReviewViewed: vi.fn() }))

const viewedMock = vi.mocked(useReviewViewed)

function file(path: string, overrides: Partial<GitDiff> = {}): GitDiff {
  return {
    file_path: path,
    is_new: false,
    is_deleted: false,
    is_renamed: false,
    lines: [],
    ...overrides,
  }
}

const TEXT = file('a.ts')
const IMAGE = file('logo.png', { is_binary: true, is_image: true })
const BINARY = file('data.bin', { is_binary: true, is_image: false })

function setup(viewed: Record<string, string> = {}) {
  const markViewed = vi.fn()
  const unmarkViewed = vi.fn()
  viewedMock.mockReturnValue({ viewed, markViewed, unmarkViewed } as never)
  const hook = renderHook(() => useReviewSurfaceModel('ws-1', [TEXT, IMAGE, BINARY], []))
  return { markViewed, unmarkViewed, hook }
}

beforeEach(() => {
  viewedMock.mockReset()
})

describe('useReviewSurfaceModel', () => {
  it('shows text files as placeholders and lists images and binaries separately', () => {
    const { hook } = setup()

    expect([...hook.result.current.placeholders.keys()]).toEqual(['a.ts'])
    expect(hook.result.current.binaries.map((entry) => [entry.path, entry.kind])).toEqual([
      ['logo.png', 'image'],
      ['data.bin', 'binary'],
    ])
    expect(viewedMock).toHaveBeenCalledWith('ws-1')
  })

  it('counts a file as viewed only while its signature is unchanged', () => {
    const current = setup({ 'a.ts': 'M||0|0' })
    const stale = setup({ 'a.ts': 'M||9|9' })

    expect([...current.hook.result.current.viewedPaths]).toEqual(['a.ts'])
    expect([...stale.hook.result.current.viewedPaths]).toEqual([])
  })

  it.each([
    { change: { path: 'a.ts', viewed: true }, marked: 1, unmarked: 0 },
    { change: { path: 'a.ts', viewed: false }, marked: 0, unmarked: 1 },
    { change: { path: 'gone.ts', viewed: true }, marked: 0, unmarked: 0 },
  ])('toggling $change marks $marked and unmarks $unmarked', ({ change, marked, unmarked }) => {
    const { hook, markViewed, unmarkViewed } = setup()

    hook.result.current.toggleViewed(change)

    expect(markViewed).toHaveBeenCalledTimes(marked)
    expect(unmarkViewed).toHaveBeenCalledTimes(unmarked)
    if (marked + unmarked > 0) {
      expect([...markViewed.mock.calls, ...unmarkViewed.mock.calls][0]).toEqual([[TEXT]])
    }
  })
})
