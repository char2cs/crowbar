import { describe, expect, it } from 'vitest'
import {
  hostDotLabel,
  hostIsUnreachable,
  hostTone,
  hostToneText,
} from '@/features/hosts/lib/probe/host-tone'
import type { HostDotState } from '@/features/hosts/types/runtime/host-dot-state'

const STATES: [HostDotState, string, string, boolean][] = [
  ['unknown', 'Status unknown', 'unsettled', false],
  ['probing', 'Checking…', 'unsettled', false],
  ['up', 'Online', 'online', false],
  ['down', 'Offline', 'offline', true],
  ['needs-repair', 'Needs pairing again', 'needs-attention', true],
  ['no-live-stream', 'Online — no live stream', 'online', false],
  ['not-available', 'Host not available', 'offline', true],
]

describe('host tone', () => {
  it.each(STATES)('%s reads as %j, tone %s, unreachable=%s', (state, label, tone, unreachable) => {
    expect(hostDotLabel(state)).toBe(label)
    expect(hostTone(state)).toBe(tone)
    expect(hostIsUnreachable(state)).toBe(unreachable)
  })

  it('hostToneText tags the element with its state and tone and keeps the given class', () => {
    const props = hostToneText('down', 'extra')
    expect(props).toMatchObject({ 'data-host-state': 'down', 'data-host-tone': 'offline' })
    expect(props.className).toContain('extra')
  })
})
