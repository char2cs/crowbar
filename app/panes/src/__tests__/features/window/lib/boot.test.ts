import { afterEach, describe, it, expect, vi, beforeEach } from 'vitest'
import { hydrateCriticalStores } from '@/features/window/lib/boot'
import type { Host } from '@/features/hosts/types/host'
const remoteHost: Host = {
  id: 'h1',
  name: 'homelab',
  endpoint: 'h1.lan:3737',
  pairedFingerprint: 'ff',
  clientId: 'client-h1',
}

const { hydrateWindowPaneLayout, placeRestoredPanesOnceSynced } = vi.hoisted(() => ({
  hydrateWindowPaneLayout: vi.fn().mockResolvedValue(undefined),
  placeRestoredPanesOnceSynced: vi.fn(),
}))
vi.mock('@/features/window/lib/hydrate', () => ({
  hydrateWindowPaneLayout,
  placeRestoredPanesOnceSynced,
}))

vi.mock('@/features/panes/lib/chat/shown-chat-feeds', () => ({
  holdShownChatFeeds: vi.fn().mockResolvedValue(undefined),
}))

const REGISTER_COMMAND = 'register_remote_host'
const LAYOUT_FAILURE = 'IndexedDB unavailable'

function installDesktopProxy(invoke: ReturnType<typeof vi.fn>): void {
  vi.stubGlobal('__TAURI_INTERNALS__', { invoke })
}

function deferred(): { promise: Promise<void>; resolve: () => void } {
  let resolve!: () => void
  const promise = new Promise<void>((done) => (resolve = done))
  return { promise, resolve }
}

function holdRegistration(
  invoke: ReturnType<typeof vi.fn>,
  order: string[],
  onStart: () => void,
): () => void {
  const gate = deferred()
  invoke.mockImplementation(async (command: string) => {
    if (command !== REGISTER_COMMAND) return
    onStart()
    await gate.promise
    order.push('registered')
  })
  return gate.resolve
}

describe('hydrateCriticalStores', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('hydrates preferences and pane layout', async () => {
    await hydrateCriticalStores()

    expect(hydrateWindowPaneLayout).toHaveBeenCalledTimes(1)
  })

  it('arms placing restored chat members after the layout', async () => {
    const order: string[] = []
    hydrateWindowPaneLayout.mockImplementation(async () => order.push('layout'))
    placeRestoredPanesOnceSynced.mockImplementation(() => order.push('place'))

    await hydrateCriticalStores()

    expect(order).toEqual(['layout', 'place'])
  })

  it('retires the storage earlier builds left behind', async () => {
    localStorage.setItem('crowbar:settings:editorEngine', '"monaco"')

    await hydrateCriticalStores()

    expect(localStorage.getItem('crowbar:settings:editorEngine')).toBeNull()
  })

  it.each([
    ['registers nothing where no remote host was ever paired', undefined, 'booted', 1],
    [
      'fails as it did when the layout read fails where no remote host was ever paired',
      new Error(LAYOUT_FAILURE),
      LAYOUT_FAILURE,
      0,
    ],
  ])('%s', async (_name, layoutFailure, outcome, placed) => {
    const invoke = vi.fn(async () => undefined)
    installDesktopProxy(invoke)
    if (layoutFailure) hydrateWindowPaneLayout.mockRejectedValueOnce(layoutFailure)

    const settled = await hydrateCriticalStores().then(
      () => 'booted',
      (error: Error) => error.message,
    )

    expect(settled).toBe(outcome)
    expect(invoke).not.toHaveBeenCalled()
    expect(placeRestoredPanesOnceSynced).toHaveBeenCalledTimes(placed)
  })
})

describe('hydrateCriticalStores on an install that has paired a remote host', () => {
  let invoke: ReturnType<typeof vi.fn>

  async function freshBoot() {
    vi.resetModules()
    const { useHostConfigStore } = await import('@/features/hosts/stores/host-config-store')
    useHostConfigStore.setState({ hosts: [remoteHost], remoteEverPaired: true })
    return (await import('@/features/window/lib/boot')).hydrateCriticalStores
  }

  beforeEach(() => {
    vi.clearAllMocks()
    invoke = vi.fn(async () => undefined)
    installDesktopProxy(invoke)
  })
  afterEach(() => {
    vi.unstubAllGlobals()
    localStorage.clear()
  })

  it('registers every saved host before the first remote read goes out', async () => {
    const order: string[] = []
    const finish = holdRegistration(invoke, order, () => order.push('register'))
    placeRestoredPanesOnceSynced.mockImplementation(() => order.push('place'))
    const hydrate = await freshBoot()

    const done = hydrate()
    await vi.waitFor(() => expect(order).toEqual(['register']))
    finish()
    await done

    expect(order).toEqual(['register', 'registered', 'place'])
    expect(invoke).toHaveBeenCalledWith(REGISTER_COMMAND, {
      hostId: remoteHost.id,
      endpoint: remoteHost.endpoint,
    })
  })

  it('waits for the hosts to register even when the layout read fails', async () => {
    const order: string[] = []
    const finish = holdRegistration(invoke, order, () => undefined)
    hydrateWindowPaneLayout.mockRejectedValueOnce(new Error(LAYOUT_FAILURE))
    const hydrate = await freshBoot()

    const settled = () => order.push('settled')
    const done = hydrate().then(settled, settled)
    await vi.waitFor(() => expect(invoke).toHaveBeenCalledWith(REGISTER_COMMAND, expect.anything()))
    await vi.waitFor(() => expect(hydrateWindowPaneLayout).toHaveBeenCalled())
    expect(order).toEqual([])
    finish()
    await done

    expect(order).toEqual(['registered', 'settled'])
  })
})
