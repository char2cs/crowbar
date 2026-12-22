import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { startHostProber } from '@/features/hosts/lib/probe/host-prober'
import { useHostConfigStore } from '@/features/hosts/stores/host-config-store'
import {
  destroyHostRuntime,
  getHostRuntime,
  subscribeHostStatuses,
} from '@/features/hosts/stores/host-runtime-registry'
import { pairRemoteHost, resetHostWorld } from '@/__tests__/__fixtures__/entities/remote-host'

const INTERVAL = 15_000

let answers: Record<string, () => Promise<Response>>
let fetchMock: ReturnType<typeof vi.fn>
let stop: (() => void) | undefined

const healthy = async () =>
  new Response(JSON.stringify({ success: true, data: { 'min-client-revision': 1 } }), {
    status: 200,
  })
const refused = async () => new Response(null, { status: 401 })
const unreachable = async () =>
  new Response(null, { status: 502, headers: { 'x-crowbar-proxy': 'host-unreachable' } })
const probesOf = (hostId: string) =>
  fetchMock.mock.calls.filter(([url]) => url === `crowbar://${hostId}/v1/hello?client-revision=1`)
    .length
const statusOf = (hostId: string) => getHostRuntime(hostId)?.getState().status

function parked(): { answer: () => Promise<Response>; release: () => void } {
  let release!: () => void
  const gate = new Promise<void>((resolve) => {
    release = resolve
  })
  return { answer: () => gate.then(healthy), release }
}

class HandScope {
  moved = () => {}
  constructor(private readonly wanted: Set<string>) {}
  wants = (hostId: string) => this.wanted.has(hostId)
  follow = (onChange: () => void) => {
    this.moved = onChange
    return () => {}
  }
}

const timed = (probedAt: number[], answer: (nth: number) => Promise<Response>) => () => {
  probedAt.push(Date.now())
  return answer(probedAt.length - 1)
}

beforeEach(() => {
  vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] })
  ;(window as unknown as Record<string, unknown>).__TAURI_INTERNALS__ = { invoke: async () => {} }
  answers = {}
  fetchMock = vi.fn((url: string) => {
    const hostId = /^crowbar:\/\/([^/]+)\//.exec(url)?.[1] ?? ''
    return answers[hostId]?.() ?? new Promise<Response>(() => {})
  })
  vi.stubGlobal('fetch', fetchMock)
})

afterEach(() => {
  stop?.()
  stop = undefined
  for (const id of ['h1', 'h2']) destroyHostRuntime(id)
  resetHostWorld()
  vi.unstubAllGlobals()
  vi.useRealTimers()
  delete (window as unknown as Record<string, unknown>).__TAURI_INTERNALS__
})

describe('startHostProber', () => {
  it('probes every configured host at once, then one interval after each answer', async () => {
    pairRemoteHost('h1')
    pairRemoteHost('h2')
    answers = { h1: healthy, h2: healthy }

    stop = startHostProber()
    await vi.waitFor(() => expect(statusOf('h1')).toBe('up'))
    await vi.waitFor(() => expect(statusOf('h2')).toBe('up'))
    expect([probesOf('h1'), probesOf('h2')]).toEqual([1, 1])

    await vi.advanceTimersByTimeAsync(INTERVAL)
    expect([probesOf('h1'), probesOf('h2')]).toEqual([2, 2])
  })

  it('probes only the hosts its scope wants, and follows the scope', async () => {
    pairRemoteHost('h1')
    pairRemoteHost('h2')
    answers = { h1: healthy, h2: healthy }
    const wanted = new Set(['h1'])
    const scope = new HandScope(wanted)

    stop = startHostProber(scope)
    await vi.waitFor(() => expect(statusOf('h1')).toBe('up'))
    expect(probesOf('h2')).toBe(0)

    wanted.delete('h1')
    wanted.add('h2')
    scope.moved()
    await vi.waitFor(() => expect(statusOf('h2')).toBe('up'))
    await vi.advanceTimersByTimeAsync(INTERVAL)
    expect([probesOf('h1'), probesOf('h2')]).toEqual([1, 2])
    expect(statusOf('h1')).toBe('up')

    useHostConfigStore.setState({ hosts: [] })
    expect(getHostRuntime('h1')).toBeUndefined()
  })

  it('drops a host its own answer makes unwanted without probing it again', async () => {
    pairRemoteHost('h1')
    answers = { h1: healthy }

    stop = startHostProber({
      wants: (hostId) => statusOf(hostId) !== 'up',
      follow: subscribeHostStatuses,
    })
    await vi.waitFor(() => expect(statusOf('h1')).toBe('up'))
    await vi.advanceTimersByTimeAsync(INTERVAL * 3)

    expect(probesOf('h1')).toBe(1)
  })

  it('never overlaps two probes of one host', async () => {
    pairRemoteHost('h1')
    const h1 = parked()
    answers = { h1: h1.answer }

    stop = startHostProber()
    await vi.advanceTimersByTimeAsync(INTERVAL * 3)
    expect(probesOf('h1')).toBe(1)

    h1.release()
    await vi.waitFor(() => expect(statusOf('h1')).toBe('up'))
    await vi.advanceTimersByTimeAsync(INTERVAL)
    expect(probesOf('h1')).toBe(2)
  })

  it('says a host it has never heard from is being checked, and keeps a known status while re-probing', async () => {
    pairRemoteHost('h1')
    let h1 = parked()
    answers = { h1: () => h1.answer() }

    stop = startHostProber()
    await vi.waitFor(() => expect(probesOf('h1')).toBe(1))
    expect(statusOf('h1')).toBe('probing')
    h1.release()
    await vi.waitFor(() => expect(statusOf('h1')).toBe('up'))

    h1 = parked()
    await vi.advanceTimersByTimeAsync(INTERVAL)
    expect(probesOf('h1')).toBe(2)
    expect(statusOf('h1')).toBe('up')
    h1.release()
  })

  it('marks a host whose token is refused as needing repair', async () => {
    pairRemoteHost('h1')
    answers = { h1: refused }

    stop = startHostProber()

    await vi.waitFor(() => expect(statusOf('h1')).toBe('needs-repair'))
  })

  it('starts probing a host configured later, and stops on its removal', async () => {
    answers = { h1: healthy }
    stop = startHostProber()
    expect(fetchMock).not.toHaveBeenCalled()

    pairRemoteHost('h1')
    await vi.waitFor(() => expect(statusOf('h1')).toBe('up'))

    useHostConfigStore.getState().removeHost('h1')
    await vi.advanceTimersByTimeAsync(INTERVAL * 2)
    expect(probesOf('h1')).toBe(1)
  })

  it('does not bring back the runtime of a host removed while its probe was out', async () => {
    pairRemoteHost('h1')
    const h1 = parked()
    answers = { h1: h1.answer }
    stop = startHostProber()
    await vi.waitFor(() => expect(probesOf('h1')).toBe(1))

    useHostConfigStore.getState().removeHost('h1')
    h1.release()
    await vi.advanceTimersByTimeAsync(INTERVAL)

    expect(getHostRuntime('h1')).toBeUndefined()
    expect(probesOf('h1')).toBe(1)
  })

  it('probes a host a stream finds down again within a second, and sees it back at once', async () => {
    pairRemoteHost('h1')
    answers = { h1: healthy }
    stop = startHostProber()
    await vi.waitFor(() => expect(statusOf('h1')).toBe('up'))

    answers = { h1: unreachable }
    getHostRuntime('h1')!.getState().setStatus('down')
    await vi.advanceTimersByTimeAsync(1_000)
    expect(probesOf('h1')).toBe(2)
    expect(statusOf('h1')).toBe('down')

    answers = { h1: healthy }
    await vi.advanceTimersByTimeAsync(2_000)
    expect(probesOf('h1')).toBe(3)
    expect(statusOf('h1')).toBe('up')
    await vi.advanceTimersByTimeAsync(INTERVAL - 1)
    expect(probesOf('h1')).toBe(3)
  })

  it.each([
    {
      behaviour: 'backs a host that stays down off to the normal interval',
      sequence: [],
      span: 50_000,
      expected: [1_000, 2_000, 4_000, 8_000, INTERVAL, INTERVAL],
    },
    {
      behaviour: 'restarts the backoff when a host that was down comes back',
      sequence: [unreachable, unreachable, healthy],
      span: 20_000,
      expected: [1_000, 2_000, INTERVAL, 1_000],
    },
  ])('$behaviour', async ({ sequence, span, expected }) => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'Date'] })
    const probedAt: number[] = []
    pairRemoteHost('h1')
    answers = { h1: timed(probedAt, (nth) => (sequence[nth] ?? unreachable)()) }
    stop = startHostProber()

    await vi.advanceTimersByTimeAsync(span)

    const gaps = probedAt.slice(1).map((at, i) => at - probedAt[i])
    expect(gaps).toEqual(expected)
    expect(statusOf('h1')).toBe('down')
  })

  it('never overlaps two probes when a stream finds the host down mid-probe', async () => {
    pairRemoteHost('h1')
    answers = { h1: healthy }
    stop = startHostProber()
    await vi.waitFor(() => expect(statusOf('h1')).toBe('up'))
    const h1 = parked()
    answers = { h1: h1.answer }
    await vi.advanceTimersByTimeAsync(INTERVAL)
    expect(probesOf('h1')).toBe(2)

    getHostRuntime('h1')!.getState().setStatus('down')
    await vi.advanceTimersByTimeAsync(INTERVAL)
    expect(probesOf('h1')).toBe(2)

    h1.release()
    await vi.waitFor(() => expect(statusOf('h1')).toBe('up'))
  })

  it('lets go of a removed host’s runtime, however it was removed', async () => {
    pairRemoteHost('h1')
    answers = { h1: healthy }
    stop = startHostProber()
    await vi.waitFor(() => expect(statusOf('h1')).toBe('up'))

    useHostConfigStore.setState({ hosts: [] })

    expect(getHostRuntime('h1')).toBeUndefined()
  })

  it('stops every probe when the app stops it', async () => {
    pairRemoteHost('h1')
    answers = { h1: healthy }
    stop = startHostProber()
    await vi.waitFor(() => expect(statusOf('h1')).toBe('up'))

    stop()
    await vi.advanceTimersByTimeAsync(INTERVAL * 2)

    expect(probesOf('h1')).toBe(1)
  })

  it('sends no probe before the saved hosts are registered with the desktop proxy', async () => {
    const registration = parked()
    ;(window as unknown as Record<string, unknown>).__TAURI_INTERNALS__ = {
      invoke: registration.answer,
    }
    vi.resetModules()
    const config = await import('@/features/hosts/stores/host-config-store')
    config.useHostConfigStore.setState({
      hosts: [{ id: 'h1', name: 'h1', endpoint: 'h1:1', pairedFingerprint: '', clientId: 'c' }],
    })
    await (await import('@/features/hosts/lib/transport/install-host-hooks')).installHostHooks()
    const prober = await import('@/features/hosts/lib/probe/host-prober')
    answers = { h1: healthy }

    stop = prober.startHostProber()
    await vi.advanceTimersByTimeAsync(INTERVAL)
    expect(fetchMock).not.toHaveBeenCalled()

    registration.release()
    await vi.waitFor(() => expect(probesOf('h1')).toBe(1))
  })
})
