import { act, renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it } from 'vitest'
import { createLocalRecord } from '@/lib/persistence/local-record'

beforeEach(() => localStorage.clear())

describe('createLocalRecord', () => {
  it('shows what is written and forgotten, each name for itself', () => {
    const colors = createLocalRecord<{ ink: string }>('colors')
    const { result } = renderHook(() => [colors.useValue('a/b'), colors.useValue('c')])
    expect(result.current).toEqual([null, null])

    act(() => colors.write('a/b', { ink: 'red' }))
    expect(result.current).toEqual([{ ink: 'red' }, null])

    act(() => colors.forget('a/b'))
    expect(result.current).toEqual([null, null])
  })

  it('has one owner: a second record of the same name reads the same', () => {
    createLocalRecord<number>('count').write('x', 3)
    expect(createLocalRecord<number>('count').read('x')).toBe(3)
    expect(createLocalRecord<number>('other').read('x')).toBeNull()
  })
})
