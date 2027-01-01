import { events } from '@crowbar/pane-sdk'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { followStatus } from '@/frame/follow-status'

vi.mock('@crowbar/pane-sdk', () => ({ events: { on: vi.fn() } }))

const onMock = vi.mocked(events.on)
const stop = vi.fn()

function announce(payload: unknown) {
  onMock.mock.calls
    .filter(([name]) => name === 'git.status-changed')
    .forEach(([, handler]) => handler(payload))
}

beforeEach(() => {
  vi.clearAllMocks()
  onMock.mockReturnValue(stop)
})

describe('followStatus', () => {
  it.each([
    ['its folder', { folderId: 'mine' }, 1],
    ['its thread', { folderId: 'f', threadIds: ['other', 'mine'] }, 1],
    ['another folder', { folderId: 'f' }, 0],
    ['other threads', { folderId: 'f', threadIds: ['other'] }, 0],
    ['nothing', null, 0],
  ])('answers an event that names %s', (_, payload, calls) => {
    const changed = vi.fn()
    followStatus('mine', changed)

    announce(payload)

    expect(changed).toHaveBeenCalledTimes(calls)
  })

  it('stops listening when told to', () => {
    followStatus('mine', vi.fn())()

    expect(stop).toHaveBeenCalledTimes(onMock.mock.calls.length)
  })
})
