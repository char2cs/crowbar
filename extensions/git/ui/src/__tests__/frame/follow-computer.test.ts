import { events } from '@crowbar/pane-sdk'
import { expect, it, vi } from 'vitest'
import { followComputer } from '@/frame/follow-computer'

vi.mock('@crowbar/pane-sdk', () => ({ events: { on: vi.fn() } }))

it('hears that its computer is back until it is told to stop', () => {
  const stop = vi.fn()
  vi.mocked(events.on).mockReturnValue(stop)
  const back = vi.fn()

  expect(followComputer(back)).toBe(stop)

  expect(events.on).toHaveBeenCalledWith('computer.back', back)
})
