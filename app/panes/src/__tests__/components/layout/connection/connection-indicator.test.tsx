import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { render, act } from '@testing-library/react'

vi.mock('@/features/window/stores/notice/toast-store', () => ({
  toast: { show: vi.fn(), dismissByKey: vi.fn() },
}))

import { toast } from '@/features/window/stores/notice/toast-store'
import {
  useConnectionStore,
  reportChannelOpened,
  reportChannelClosed,
  reportMigrating,
} from '@/lib/ws/connection/connection-store'
import { ConnectionIndicator } from '@/components/layout/connection/connection-indicator'

const SHOW_DELAY_MS = 500

function flapConnection() {
  act(() => {
    useConnectionStore.setState({ status: 'disconnected' })
  })
  act(() => {
    vi.advanceTimersByTime(SHOW_DELAY_MS)
  })
  act(() => {
    useConnectionStore.setState({ status: 'connected' })
  })
}

function shown() {
  return vi.mocked(toast.show).mock.calls.map(([opts]) => opts)
}

beforeEach(() => {
  vi.clearAllMocks()
  useConnectionStore.setState(useConnectionStore.getInitialState())
  vi.useFakeTimers()
})

afterEach(() => {
  vi.useRealTimers()
})

describe('ConnectionIndicator', () => {
  it('renders nothing', () => {
    const { container } = render(<ConnectionIndicator />)
    expect(container).toBeEmptyDOMElement()
  })

  it('fires a persistent warning toast once the disconnect outlasts the debounce', () => {
    render(<ConnectionIndicator />)

    act(() => {
      useConnectionStore.setState({ status: 'disconnected' })
    })
    expect(toast.show).not.toHaveBeenCalled()

    act(() => {
      vi.advanceTimersByTime(SHOW_DELAY_MS)
    })

    expect(toast.show).toHaveBeenCalledTimes(1)
    const arg = (toast.show as unknown as { mock: { calls: unknown[][] } }).mock.calls[0][0] as {
      type: string
      key: string
      duration?: number
    }
    expect(arg.type).toBe('warning')
    expect(arg.key).toBe('connection-indicator')
    expect(arg.duration).toBe(0)
  })

  it('does not fire for a blip shorter than the debounce', () => {
    render(<ConnectionIndicator />)

    act(() => {
      useConnectionStore.setState({ status: 'disconnected' })
    })
    act(() => {
      vi.advanceTimersByTime(SHOW_DELAY_MS - 100)
    })
    act(() => {
      useConnectionStore.setState({ status: 'connected' })
    })
    act(() => {
      vi.advanceTimersByTime(SHOW_DELAY_MS)
    })

    expect(toast.show).not.toHaveBeenCalled()
    expect(toast.dismissByKey).not.toHaveBeenCalled()
  })

  it('dismisses the warning and confirms recovery once a channel reconnects', () => {
    render(<ConnectionIndicator />)

    act(() => {
      useConnectionStore.setState({ status: 'disconnected' })
    })
    act(() => {
      vi.advanceTimersByTime(SHOW_DELAY_MS)
    })
    expect(toast.show).toHaveBeenCalledTimes(1)

    act(() => {
      useConnectionStore.setState({ status: 'connected' })
    })

    expect(toast.dismissByKey).toHaveBeenCalledWith('connection-indicator')
    expect(toast.show).toHaveBeenCalledTimes(2)
    const successArg = (toast.show as unknown as { mock: { calls: unknown[][] } }).mock
      .calls[1][0] as { type: string; key: string }
    expect(successArg.type).toBe('success')
    expect(successArg.key).toBe('connection-indicator')
  })

  it('does not stack duplicate toasts across repeated reconnect attempts', () => {
    render(<ConnectionIndicator />)

    for (const _attempt of [1, 2, 3]) flapConnection()

    const keysUsed = new Set(
      (toast.show as unknown as { mock: { calls: unknown[][] } }).mock.calls.map(
        (call) => (call[0] as { key: string }).key,
      ),
    )
    expect(keysUsed).toEqual(new Set(['connection-indicator']))
    expect(toast.show).toHaveBeenCalledTimes(6)
  })

  it.each([
    {
      name: 'a migrating daemon shows its step instead of Reconnecting',
      report: {
        message: 'Crowbar is upgrading its data (step 2 of 5: chat-ledger)',
        step: { index: 2, total: 5, name: 'chat-ledger' },
      },
      toast: {
        message: 'Crowbar is upgrading its data',
        description: 'Step 2 of 5: chat-ledger',
        key: 'connection-indicator',
        duration: 0,
      },
    },
    {
      name: 'a daemon starting before its first step says Crowbar is starting',
      report: { message: 'Crowbar is starting' },
      toast: { message: 'Crowbar is starting', description: undefined },
    },
  ])('$name', ({ report, toast: expected }) => {
    render(<ConnectionIndicator />)

    act(() => {
      reportChannelClosed('/v1/ws/git', 'local')
      reportMigrating(report)
    })
    act(() => {
      vi.advanceTimersByTime(SHOW_DELAY_MS)
    })

    expect(shown()).toEqual([expect.objectContaining(expected)])
  })

  it('the upgrade toast gives way to Reconnected when a socket opens', () => {
    render(<ConnectionIndicator />)
    act(() => {
      reportChannelClosed('/v1/ws/git', 'local')
      reportMigrating({ message: 'm', step: { index: 1, total: 2, name: 'chat-ledger' } })
    })

    act(() => {
      reportChannelOpened('/v1/ws/git', 'local')
    })

    expect(toast.dismissByKey).toHaveBeenCalledWith('connection-indicator')
    expect(shown().at(-1)).toEqual(
      expect.objectContaining({ message: 'Reconnected', key: 'connection-indicator' }),
    )
  })
})
