import { expect, test } from 'bun:test'
import { megabytesIn, percentIn } from './load.mjs'

test.each([
  ['Crowbar [71]: 64-bit    Footprint: 85 MB (16384 bytes per page)', 85],
  ['Crowbar [71]: 64-bit    Footprint: 1.5 GB (16384 bytes per page)', 1536],
  ['Crowbar [71]: 64-bit    Footprint: 5120 KB (16384 bytes per page)', 5],
])('the memory in %p', (report, megabytes) => {
  expect(megabytesIn(report)).toBe(megabytes)
})

test('the processor of the second sample counts', () => {
  const sample = (load) => `Processes: 512 total\n\nPID    %CPU\n4711   ${load}\n`
  expect(percentIn(sample('0.0') + sample('12.4'), 4711)).toBe(12.4)
})

test('a report without the app is said', () => {
  expect(() => megabytesIn('no such process')).toThrow('no such process')
  expect(() => percentIn('PID %CPU\n12 3.0', 4711)).toThrow('did not show the app')
})
