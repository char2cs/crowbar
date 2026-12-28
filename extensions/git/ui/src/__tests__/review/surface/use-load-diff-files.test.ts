import type { FileDiffMetadata } from '@pierre/diffs'
import { renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { getFileSides } from '@/review/gitcall/patch-api'
import { useLoadDiffFiles } from '@/review/surface/use-load-diff-files'

vi.mock('@/review/gitcall/patch-api', () => ({ getFileSides: vi.fn() }))

const sidesMock = vi.mocked(getFileSides)

function fileDiff(name: string, prevName?: string): FileDiffMetadata {
  return { name, prevName } as FileDiffMetadata
}

beforeEach(() => {
  sidesMock.mockReset()
})

describe('useLoadDiffFiles', () => {
  it('loads both sides of a renamed file under their own names', async () => {
    sidesMock.mockResolvedValue({ old: 'before', new: 'after' })
    const { result } = renderHook(() => useLoadDiffFiles('ws-1', 'abc'))

    const files = await result.current(fileDiff('new.ts', 'old.ts'))

    expect(sidesMock).toHaveBeenCalledWith(
      { wsId: 'ws-1', commit: 'abc' },
      { path: 'new.ts', oldPath: 'old.ts' },
    )
    expect(files).toEqual({
      oldFile: { name: 'old.ts', contents: 'before' },
      newFile: { name: 'new.ts', contents: 'after' },
    })
  })

  it.each([{ sides: { old: null, new: 'x' } }, { sides: { old: 'x', new: null } }])(
    'refuses to reveal lines when a side is missing: $sides',
    async ({ sides }) => {
      sidesMock.mockResolvedValue(sides)
      const { result } = renderHook(() => useLoadDiffFiles('ws-1', undefined))

      await expect(result.current(fileDiff('a.ts'))).rejects.toThrow('a side is missing')
    },
  )
})
