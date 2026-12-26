import { describe, expect, it, vi } from 'vitest'
import { foundSink, loadedSink } from '@/review/read/loaded-sink'

describe('loadedSink', () => {
  it('hands the value over, then says it has loaded', () => {
    const calls: string[] = []
    const sink = loadedSink<string>(
      (value) => calls.push(`value:${value}`),
      () => calls.push('loaded'),
      () => calls.push('failed'),
    )

    sink.arrived('x')

    expect(calls).toEqual(['value:x', 'loaded'])
  })

  it('tells when the read failed without handing a value over', () => {
    const calls: string[] = []
    const sink = loadedSink<string>(
      (value) => calls.push(`value:${value}`),
      () => calls.push('loaded'),
      () => calls.push('failed'),
    )

    sink.failed(new Error('offline'))

    expect(calls).toEqual(['failed'])
  })
})

describe('foundSink', () => {
  it.each([
    ['keeps a found value', 'found', ['found']],
    ['ignores nothing found', null, []],
  ])('%s', (_name, arrived, kept) => {
    const setFound = vi.fn()

    foundSink<string>(setFound, vi.fn()).arrived(arrived)

    expect(setFound.mock.calls.map(([found]) => found)).toEqual(kept)
  })

  it('tells when the read failed', () => {
    const onFailed = vi.fn()

    foundSink<string>(vi.fn(), onFailed).failed(new Error('offline'))

    expect(onFailed).toHaveBeenCalledTimes(1)
  })
})
