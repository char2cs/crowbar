import { afterEach, beforeEach, describe, expect, it, vi, type MockInstance } from 'vitest'
import { installGlobalReporting, report, reportBackground } from '@/lib/errors/report'
import { UserFacingError } from '@/lib/errors/user-facing-error'
import { ApiError } from '@/lib/errors/problem/api-error'
import { OperationFailedError } from '@/lib/errors/operation-failed-error'
import { useDaemonHaltStore } from '@/features/window/stores/notice/daemon-halt-store'
import { toastManager } from '@/lib/interaction/toast-manager'

const UNEXPLAINED = 'Something went wrong — details are in the log'

vi.mock('@/lib/interaction/toast-manager', () => ({ toastManager: { add: vi.fn() } }))

const target = new EventTarget() as Window
let dispose: () => void
let logged: MockInstance<typeof console.error>

function reject(reason: unknown): Event {
  const event = Object.assign(new Event('unhandledrejection', { cancelable: true }), { reason })
  target.dispatchEvent(event)
  return event
}

function cancelled(): Error {
  const canceled = new Error('Canceled')
  canceled.name = 'Canceled'
  return canceled
}

const expected: [string, unknown][] = [
  ['an AbortError', new DOMException('aborted', 'AbortError')],
  ['a Monaco Canceled', cancelled()],
  ['a stale entity the daemon no longer has', new ApiError('chat not found', 404)],
  ['a daemon that is not running yet', new ApiError('starting', 503, 'daemon_unavailable')],
  [
    'an unreachable remote host',
    new ApiError('unreachable', 503, 'host_unreachable', { hostId: 'h1' }),
  ],
  [
    'a failed operation the operations watcher showed',
    new OperationFailedError({ code: 'conflict', message: 'held' }, 'op1'),
  ],
]

beforeEach(() => {
  vi.clearAllMocks()
  useDaemonHaltStore.getState().clear()
  logged = vi.spyOn(console, 'error').mockImplementation(() => {})
  dispose = installGlobalReporting(target)
})

afterEach(() => {
  dispose()
  logged.mockRestore()
})

describe('an unhandled rejection', () => {
  it('is never shown to the user: a bug is logged once with its error', () => {
    const bug = new TypeError("cannot read properties of undefined (reading 'id')")

    const event = reject(bug)

    expect(toastManager.add).not.toHaveBeenCalled()
    expect(logged).toHaveBeenCalledTimes(1)
    expect(logged).toHaveBeenCalledWith(expect.any(String), bug)
    expect(event.defaultPrevented).toBe(true)
  })

  it('logs a worded refusal too, since no action owns it', () => {
    reject(new ApiError('disk gone', 500))

    expect(toastManager.add).not.toHaveBeenCalled()
    expect(logged).toHaveBeenCalledTimes(1)
  })

  it.each(expected)('of %s is neither shown nor logged', (_, reason) => {
    reject(reason)

    expect(toastManager.add).not.toHaveBeenCalled()
    expect(logged).not.toHaveBeenCalled()
  })

  it('of a daemon_halted problem halts', () => {
    reject(new ApiError('layout 9 is newer than this Crowbar knows', 503, 'daemon_halted'))

    expect(useDaemonHaltStore.getState().message).toBe('layout 9 is newer than this Crowbar knows')
    expect(toastManager.add).not.toHaveBeenCalled()
  })

  it('is no longer heard after dispose', () => {
    dispose()
    const event = reject(new Error('again'))

    expect(event.defaultPrevented).toBe(false)
    expect(logged).not.toHaveBeenCalled()
  })
})

describe('reportBackground', () => {
  it('logs an unexpected failure under its action and never toasts', () => {
    const bug = new Error('frame without a scope')

    reportBackground(bug, { action: 'Stream' })

    expect(logged).toHaveBeenCalledWith('Stream:', bug)
    expect(toastManager.add).not.toHaveBeenCalled()
  })

  it.each(expected)('stays quiet about %s', (_, error) => {
    reportBackground(error, { action: 'Refresh git status' })

    expect(logged).not.toHaveBeenCalled()
    expect(toastManager.add).not.toHaveBeenCalled()
  })
})

describe('report', () => {
  it('toasts the action as the title and the problem message as the description', () => {
    report(new ApiError('held by another chat', 409, 'chat_busy'), { action: 'Send' })

    expect(toastManager.add).toHaveBeenCalledWith({
      id: 'Send',
      type: 'error',
      title: 'Send',
      description: 'held by another chat',
    })
  })

  it('ignores an AbortError, a Monaco Canceled and a failed operation', () => {
    report(new DOMException('aborted', 'AbortError'), { action: 'Open' })
    report(cancelled(), { action: 'Open' })
    report(new OperationFailedError({ code: 'conflict', message: 'held' }, 'op1'), {
      action: 'Open',
    })

    expect(toastManager.add).not.toHaveBeenCalled()
  })

  it('still tells the user their own action found its entity gone', () => {
    report(new ApiError('chat not found', 404), { action: 'Rename' })

    expect(toastManager.add).toHaveBeenCalledWith(
      expect.objectContaining({ description: 'chat not found' }),
    )
  })

  it('keeps a client Error’s own text out of an action’s toast, and logs it once', () => {
    const bug = new Error('no active workspace for paste')

    report(bug, { action: 'Paste failed' })

    expect(toastManager.add).toHaveBeenCalledWith({
      id: 'Paste failed',
      type: 'error',
      title: 'Paste failed',
      description: UNEXPLAINED,
    })
    expect(logged).toHaveBeenCalledTimes(1)
    expect(logged).toHaveBeenCalledWith(expect.any(String), bug)
  })

  it('shows a sentence written for the user as it is, logging nothing', () => {
    report(new UserFacingError('The saved prompts are full.'), { action: 'Save prompt' })

    expect(toastManager.add).toHaveBeenCalledWith(
      expect.objectContaining({ description: 'The saved prompts are full.' }),
    )
    expect(logged).not.toHaveBeenCalled()
  })

  it('words a throw that is not an Error with the caller’s fallback, never its String()', () => {
    report({ status: 'gone' }, { action: 'Rename', fallback: 'request failed' })
    report({ status: 'gone' }, { action: 'Move' })
    report(new ApiError('disk full', 507), { action: 'Save', fallback: 'request failed' })

    const descriptions = vi.mocked(toastManager.add).mock.calls.map(([t]) => t.description)
    expect(descriptions).toEqual(['request failed', undefined, 'disk full'])
  })
})
