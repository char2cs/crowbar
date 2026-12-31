import { describe, expect, test } from 'bun:test'
import { lastWordsOf, mainThreadIn } from './silence.mjs'

const SAMPLE = `Sampling process 81 for 2 seconds
Call graph:
    1705 Thread_9001   DispatchQueue_1: com.apple.main-thread  (serial)
    + 1705 start  (in dyld) + 6076
    +   1705 -[UIView drawRect:]  (in UIKitCore) + 12
    1705 Thread_9002
    + 1705 mach_msg2_trap  (in libsystem_kernel.dylib) + 8

Total number in stack`

describe('why the app is silent', () => {
  test('the main thread is told, and no other', () => {
    expect(mainThreadIn(SAMPLE)).toEqual([
      '  1705 Thread_9001   DispatchQueue_1: com.apple.main-thread  (serial)',
      '  + 1705 start  (in dyld) + 6076',
      '  +   1705 -[UIView drawRect:]  (in UIKitCore) + 12',
    ])
  })

  test('of a deep stack the end is told, where it stands', () => {
    const deep = Array.from({ length: 30 }, (_, at) => `    + 9 frame${at}`)
    const told = mainThreadIn(['Call graph:', '    9 Thread_1', ...deep].join('\n'))
    expect(told).toHaveLength(12)
    expect(told.at(-1)).toBe('  + 9 frame29')
  })

  test('the last steps of the driver are told', () => {
    const log = `t = nothing\n    t =     1.20s Wait for app to idle\nnoise\n    t =    21.00s Checking`
    expect(lastWordsOf(`Testing started\n${log}`)).toEqual([
      '  t = nothing',
      '  t =     1.20s Wait for app to idle',
      '  t =    21.00s Checking',
    ])
  })

  test('without a sample or a log that is said', () => {
    expect([mainThreadIn(''), lastWordsOf('')]).toEqual([
      ['  nothing is known'],
      ['  nothing is known'],
    ])
  })
})
