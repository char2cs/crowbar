import { describe, expect, it, vi } from 'vitest'
import { disposeOnHotReload } from '@/lib/build/hot-reload'

describe('disposeOnHotReload', () => {
  it('runs the stop function when the module is hot-replaced', () => {
    const stop = vi.fn()
    let replace = () => {}
    disposeOnHotReload({ dispose: (callback) => (replace = callback) }, stop)
    expect(stop).not.toHaveBeenCalled()
    replace()
    expect(stop).toHaveBeenCalledTimes(1)
  })

  it('does nothing outside a hot-reload session', () => {
    const stop = vi.fn()
    disposeOnHotReload(undefined, stop)
    expect(stop).not.toHaveBeenCalled()
  })
})
