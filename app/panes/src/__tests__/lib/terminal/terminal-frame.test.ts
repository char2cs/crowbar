import { describe, expect, it } from 'vitest'

import { decodeFrame } from '@/lib/terminal/terminal-frame'

function binary(...bytes: number[]): ArrayBuffer {
  return new Uint8Array(bytes).buffer
}

describe('decodeFrame', () => {
  it.each([
    ['an empty binary frame', binary(), null],
    ['an unknown binary tag', binary(2, 65), null],
    ['a non-exit text frame', JSON.stringify({ type: 'resize' }), null],
    ['malformed text', '{nope', null],
    ['a value that is neither text nor binary', 42, null],
    ['an exit frame without a code', JSON.stringify({ type: 'exit' }), { exit: true, code: -1 }],
    [
      'an exit frame with a code',
      JSON.stringify({ type: 'exit', code: 7 }),
      { exit: true, code: 7 },
    ],
    ['an output frame', binary(0, 65), { data: new Uint8Array([65]), snapshot: false }],
    ['a snapshot frame', binary(1, 66), { data: new Uint8Array([66]), snapshot: true }],
  ])('decodes %s', (_name, raw, expected) => {
    expect(decodeFrame(raw)).toEqual(expected)
  })
})
