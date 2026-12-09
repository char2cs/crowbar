import { describe, expect, it, vi } from 'vitest'
import { foundSink, loadedSink } from '@/review/lib/loaded-sink'

describe('loadedSink', () => {
  it('hands the value over, then says it has loaded', () => {
    const calls: string[] = []
    const sink = loadedSink<string>(
      (value) => calls.push(`value:${value}`),
      () => calls.push('loaded'),
    )

    sink.arrived('x')

    expect(calls).toEqual(['value:x', 'loaded'])
  })
})

describe('foundSink', () => {
  it.each([
    ['keeps a found value', 'found', ['found']],
    ['ignores nothing found', null, []],
  ])('%s', (_name, arrived, kept) => {
    const setFound = vi.fn()

    foundSink<string>(setFound).arrived(arrived)

    expect(setFound.mock.calls.map(([found]) => found)).toEqual(kept)
  })
})
