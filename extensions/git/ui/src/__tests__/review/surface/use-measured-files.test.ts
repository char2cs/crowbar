import { act, renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { deferred } from '@/__tests__/__fixtures__/deferred'
import { listed } from '@/__tests__/__fixtures__/listed'
import type { ListedFile } from '@/listing/listed-file'
import { getListedFile } from '@/listing/listing-api'
import { useMeasuredFiles } from '@/review/surface/use-measured-files'

vi.mock('@/listing/listing-api', () => ({ getListedFile: vi.fn() }))

const measureMock = vi.mocked(getListedFile)

const PART = { offset: 0, lines: 9, oldStart: 1, newStart: 1, context: 1, added: 1, removed: 1 }

const NEW = listed('new.json', { status: 'untracked', additions: 0 })

function measured(parts: number): ListedFile {
  const cut = Array.from({ length: parts }, (_, at) => ({ ...PART, offset: at * 9 }))
  return listed('new.json', { status: 'untracked', additions: 99, parts: cut })
}

function setup() {
  const scope = { wsId: 'w' }
  const initialProps: { files: readonly ListedFile[] } = { files: [NEW] }
  const hook = renderHook(({ files }) => useMeasuredFiles(scope, files), { initialProps })
  const partsOf = (file: ListedFile) => hook.result.current.measuredFile(file).parts?.length
  const relist = (file: ListedFile) => act(async () => hook.rerender({ files: [file] }))
  act(() => hook.result.current.measure(measured(2)))
  return { hook, partsOf, relist }
}

beforeEach(() => {
  measureMock.mockReset()
})

describe('useMeasuredFiles', () => {
  it('gives a listed file its measured parts, and leaves other files alone', () => {
    const { hook, partsOf } = setup()
    const other = listed('other.ts')
    expect(partsOf(NEW)).toBe(2)
    expect(hook.result.current.measuredFile(other)).toBe(other)
    expect(measureMock).not.toHaveBeenCalled()
  })

  it('measures again when the list was read again, and shows the old parts until then', async () => {
    const { partsOf, relist } = setup()
    const answer = deferred<ListedFile | undefined>()
    measureMock.mockReturnValueOnce(answer.promise)
    const again = { ...NEW }

    await relist(again)
    expect(partsOf(again)).toBe(2)
    await act(async () => answer.resolve(measured(3)))

    expect(partsOf(again)).toBe(3)
    expect(measureMock.mock.calls).toEqual([[{ wsId: 'w', commit: undefined }, 'new.json']])
  })

  it.each([
    { name: 'is short now', answer: () => Promise.resolve(NEW) },
    { name: 'is gone', answer: () => Promise.resolve(undefined) },
    { name: 'cannot be measured', answer: () => Promise.reject(new Error('git')) },
  ])('shows a file in one piece again when it $name', async ({ answer }) => {
    const { partsOf, relist } = setup()
    measureMock.mockImplementation(answer)
    const again = { ...NEW }

    await relist(again)

    expect(partsOf(again)).toBeUndefined()
    expect(measureMock).toHaveBeenCalledTimes(1)
  })

  it('takes the parts of the list over measured ones', () => {
    expect(setup().partsOf(measured(5))).toBe(5)
  })
})
