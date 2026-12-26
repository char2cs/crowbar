import { afterEach, describe, expect, it, vi } from 'vitest'
import { enableReactScan } from '@/lib/perf/enable-react-scan'

const scanner = vi.hoisted(() => ({ scan: vi.fn() }))
vi.mock('react-scan', () => scanner)

describe('enableReactScan', () => {
  afterEach(() => {
    scanner.scan.mockClear()
    localStorage.clear()
  })

  it.each([
    ['1', 1],
    ['0', 0],
    [null, 0],
  ])('with the flag set to %s starts the scanner %i time(s)', async (flag, calls) => {
    if (flag !== null) localStorage.setItem('crowbar:react-scan', flag)
    enableReactScan()
    await vi.waitFor(() => expect(scanner.scan).toHaveBeenCalledTimes(calls), { timeout: 200 })
    if (calls > 0) expect(scanner.scan).toHaveBeenCalledWith({ enabled: true, log: false })
  })
})
