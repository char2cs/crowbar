import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { FooterPull } from '@/features/agent/composer/new-thread-footer/slot-pull/footer-pull'
import { extensionStore } from '@/core/entities/extension/extension-store'
import { startStream } from '@/core/stream/stream'
import { streamDaemon } from '@/__tests__/__fixtures__/daemon/stream-daemon'
import * as reports from '@/__tests__/__fixtures__/daemon/reports'

const question = {
  draftId: 'draft-1',
  hostId: 'local',
  spaceId: 's1',
  folderId: '',
  mode: 'new' as const,
}
const pending = { extension: 'git', status: 'pending' }
const failed = { extension: 'git', status: 'failed' }
const silent = [{ extensionId: 'git', name: 'Git' }]

let answer: () => Response
const listed = (data: unknown[]) => () => Response.json({ success: true, data })
const refused = () => Response.json({ success: false, error: 'boom' }, { status: 500 })
const fetched = vi.fn(async () => answer())

const stops: (() => void)[] = []

function open(): FooterPull {
  const pull = new FooterPull(question, () => {})
  stops.push(startStream(), () => pull.close())
  return pull
}

const signal = (scope: string) => streamDaemon.deliver({ t: 'signal', scope, kind: 'slot.changed' })

beforeEach(() => {
  extensionStore.getState().keepContributions('local', [{ id: 'git', name: 'Git' } as never])
  answer = listed([pending])
  fetched.mockClear()
  vi.stubGlobal('fetch', fetched)
})

afterEach(() => {
  stops.splice(0).forEach((stop) => stop())
  extensionStore.getState().forgetHost('local')
  vi.unstubAllGlobals()
  vi.useRealTimers()
})

describe('FooterPull', () => {
  it.each([
    ['its Space', 'space:s1', 3],
    ['another Space', 'space:s2', 2],
  ])('hears slot.changed of %s', async (_name, scope, reads) => {
    open()
    await vi.waitFor(() => expect(fetched).toHaveBeenCalledOnce())

    signal(scope)
    signal('space:s1')

    await vi.waitFor(() => expect(fetched).toHaveBeenCalledTimes(reads))
  })

  it('waits two seconds for a silent contributor, then says so until Retry', async () => {
    vi.useFakeTimers()
    const pull = open()
    await vi.advanceTimersByTimeAsync(1999)
    expect(pull.state()).toEqual({ waiting: ['git'], didNotAnswer: [] })

    await vi.advanceTimersByTimeAsync(1)
    expect(pull.state()).toEqual({ waiting: [], didNotAnswer: silent })

    pull.retry()
    expect(pull.state()).toEqual({ waiting: ['git'], didNotAnswer: [] })
    await vi.advanceTimersByTimeAsync(2000)
    expect(pull.state()).toEqual({ waiting: [], didNotAnswer: silent })
    expect(fetched).toHaveBeenCalledTimes(2)
  })

  it('puts the answer back and says why when Retry is refused', async () => {
    const toasts = reports.watchToasts()
    answer = listed([failed])
    const pull = open()
    await vi.waitFor(() => expect(pull.state().didNotAnswer).toEqual(silent))

    answer = refused
    pull.retry()
    expect(pull.state().waiting).toEqual(['git'])

    await vi.waitFor(() => expect(pull.state().didNotAnswer).toEqual(silent))
    reports.expectReported(toasts, 'Could not load the new thread options', 'boom')
  })
})
