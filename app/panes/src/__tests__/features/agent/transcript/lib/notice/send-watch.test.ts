import { describe, expect, it } from 'vitest'
import { SendWatch } from '@/features/agent/transcript/lib/notice/send-watch'

const change = (newest: string | null, parts: object = {}) => ({
  newest,
  sending: false,
  working: false,
  landed: () => true,
  ...parts,
})

describe('SendWatch', () => {
  it.each([
    {
      name: 'a prompt that is being sent while nothing works',
      steps: [change(null), change('r2', { sending: true })],
      pins: [null, 'p:r2'],
    },
    {
      name: 'a prompt queued behind a running turn',
      steps: [change(null), change('r2', { working: true }), change('r2', { sending: true })],
      pins: [null, null, 'p:r2'],
    },
    {
      name: 'a prompt that was on its way before the watch began, never pinned',
      steps: [change('r1', { sending: true }), change('r1', { sending: true })],
      pins: [null, null],
    },
    {
      name: 'a prompt that left once its row landed',
      steps: [change(null), change('r2', { working: true }), change(null)],
      pins: [null, null, 'p:r2'],
    },
    {
      name: 'a prompt that left before its row landed',
      steps: [change(null), change('r2', { working: true }), change(null, { landed: () => false })],
      pins: [null, null, null],
    },
  ])('answers for $name', ({ steps, pins }) => {
    const watch = new SendWatch()
    expect(steps.map((step) => watch.pinFor(step))).toEqual(pins)
  })
})
