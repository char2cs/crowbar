import { describe, expect, it } from 'vitest'
import type { PaneFrame } from '@/sdk/pane/pane-frame'
import type { ShellFrame } from '@/sdk/shell/shell-frame'
import paneWires from '../../../../../crates/protocol/tests/fixtures/pane_frames.json'
import shellWires from '../../../../../crates/protocol/tests/fixtures/shell_frames.json'

describe('page protocol frames', () => {
  it.each(paneWires as string[])('a page frame keeps its wire shape: %s', (wire) => {
    const frame = JSON.parse(wire) as PaneFrame
    expect(typeof frame.kind).toBe('string')
    expect(JSON.stringify(frame)).toBe(wire)
  })

  it.each(shellWires as string[])('a shell frame keeps its wire shape: %s', (wire) => {
    const frame = JSON.parse(wire) as ShellFrame
    expect(typeof frame.kind).toBe('string')
    expect(JSON.stringify(frame)).toBe(wire)
  })
})
