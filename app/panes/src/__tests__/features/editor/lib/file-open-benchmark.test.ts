import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

const { logger, frontendTrace } = vi.hoisted(() => ({
  logger: { info: vi.fn(), debug: vi.fn(), metric: vi.fn() },
  frontendTrace: vi.fn(),
}))
vi.mock('@/features/editor/lib/logger', () => ({ logger }))
vi.mock('@/lib/diagnostic/frontend-trace', () => ({ frontendTrace }))

import { fileOpenBenchmark } from '@/features/editor/lib/file-open-benchmark'

let clock = 0

function advance(ms: number): void {
  clock += ms
}

beforeEach(() => {
  clock = 1000
  vi.spyOn(performance, 'now').mockImplementation(() => clock)
})

afterEach(() => {
  fileOpenBenchmark.cancel('/ws/src/a.ts')
  vi.restoreAllMocks()
  vi.clearAllMocks()
})

describe('fileOpenBenchmark', () => {
  it('tracks a session from start to finish', () => {
    expect(fileOpenBenchmark.has('/ws/src/a.ts')).toBe(false)
    fileOpenBenchmark.start('/ws/src/a.ts')
    expect(fileOpenBenchmark.has('/ws/src/a.ts')).toBe(true)
    fileOpenBenchmark.finish('/ws/src/a.ts')
    expect(fileOpenBenchmark.has('/ws/src/a.ts')).toBe(false)
  })

  it('reports each phase with its duration and the total', () => {
    fileOpenBenchmark.start('/ws/src/a.ts')
    advance(100)
    fileOpenBenchmark.mark('/ws/src/a.ts', 'read', '12 lines')
    advance(50)
    fileOpenBenchmark.finish('/ws/src/a.ts', 'done', undefined, {
      lineCount: 12,
      contentLength: 300,
      largeContentMode: false,
    })

    expect(logger.info).toHaveBeenCalledWith(
      'FileOpenBenchmark',
      'a.ts read=100.0ms (12 lines) | done=50.0ms | total=150.0ms',
    )
    expect(logger.metric).toHaveBeenCalledWith(
      'crowbar:file-open file=a.ts type=ts lines=12 seconds=0.150 chars=300 large=false',
    )
  })

  it('keeps an existing session when started again with ensureStarted', () => {
    fileOpenBenchmark.ensureStarted('/ws/src/a.ts')
    advance(40)
    fileOpenBenchmark.ensureStarted('/ws/src/a.ts')
    advance(10)
    fileOpenBenchmark.finish('/ws/src/a.ts')
    expect(logger.info).toHaveBeenCalledWith('FileOpenBenchmark', 'a.ts done=50.0ms | total=50.0ms')
  })

  it('restarts the session with start', () => {
    fileOpenBenchmark.start('/ws/src/a.ts')
    advance(500)
    fileOpenBenchmark.start('/ws/src/a.ts', 'again')
    advance(5)
    fileOpenBenchmark.finish('/ws/src/a.ts')
    expect(logger.info).toHaveBeenCalledWith(
      'FileOpenBenchmark',
      'a.ts start=0.0ms (again) | done=5.0ms | total=5.0ms',
    )
  })

  it.each([
    [100, 'info'],
    [250, 'warn'],
    [800, 'error'],
  ])('traces a %sms open at level %s', (elapsed, level) => {
    fileOpenBenchmark.start('/ws/src/a.ts')
    advance(elapsed)
    fileOpenBenchmark.finish('/ws/src/a.ts')
    expect(frontendTrace).toHaveBeenCalledWith(
      level,
      'bench:file-open',
      'a.ts',
      expect.objectContaining({ totalMs: elapsed, fileType: 'ts' }),
    )
  })

  it('ignores marks and finishes for a path without a session', () => {
    fileOpenBenchmark.mark('/ws/none.ts', 'x')
    fileOpenBenchmark.finish('/ws/none.ts')
    expect(logger.info).not.toHaveBeenCalled()
  })

  it('logs a cancelled session at debug level and drops it', () => {
    fileOpenBenchmark.start('/ws/src/a.ts')
    advance(20)
    fileOpenBenchmark.cancel('/ws/src/a.ts', 'switched')
    expect(logger.debug).toHaveBeenCalledWith(
      'FileOpenBenchmark',
      '/ws/src/a.ts -> a.ts switched=20.0ms | total=20.0ms',
    )
    expect(fileOpenBenchmark.has('/ws/src/a.ts')).toBe(false)
  })

  it.each([
    ['/ws/Makefile', 'none'],
    ['/ws/dir/', 'none'],
    ['/ws/README.MD', 'md'],
  ])('derives the file type of %s as %s', (path, fileType) => {
    fileOpenBenchmark.start(path)
    fileOpenBenchmark.finish(path)
    expect(logger.metric).toHaveBeenCalledWith(expect.stringContaining(`type=${fileType} `))
  })
})
