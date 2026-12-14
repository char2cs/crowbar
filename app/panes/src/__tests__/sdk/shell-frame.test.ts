import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { describe, expect, it } from 'vitest'
import type { PaneFrame } from '@/sdk/pane-frame'
import type { ShellFrame } from '@/sdk/shell-frame'

const fixtures = resolve(__dirname, '../../../../crates/protocol/tests/fixtures')

function wires(name: string): string[] {
  return JSON.parse(readFileSync(resolve(fixtures, name), 'utf-8')) as string[]
}

describe('page protocol frames', () => {
  it.each(wires('pane_frames.json'))('a page frame keeps its wire shape: %s', (wire) => {
    const frame = JSON.parse(wire) as PaneFrame
    expect(typeof frame.kind).toBe('string')
    expect(JSON.stringify(frame)).toBe(wire)
  })

  it.each(wires('shell_frames.json'))('a shell frame keeps its wire shape: %s', (wire) => {
    const frame = JSON.parse(wire) as ShellFrame
    expect(typeof frame.kind).toBe('string')
    expect(JSON.stringify(frame)).toBe(wire)
  })
})
