import { afterEach, describe, it, expect, vi, beforeEach } from 'vitest'
import { hydrateCriticalStores } from '@/features/window/lib/boot'
import type { Host } from '@/features/hosts/types'

const remoteHost: Host = {
  id: 'h1',
  name: 'homelab',
  endpoint: 'h1.lan:3737',
  pairedFingerprint: 'ff',
  clientId: 'client-h1',
}

const { hydrateSidebar, hydrateWindowPaneLayout, placeRestoredPanesOnceSynced } = vi.hoisted(
  () => ({
    hydrateSidebar: vi.fn().mockResolvedValue(undefined),
    hydrateWindowPaneLayout: vi.fn().mockResolvedValue(undefined),
    placeRestoredPanesOnceSynced: vi.fn(),
  }),
)
vi.mock('@/features/window/lib/hydrate', () => ({
  hydrateSidebar,
  hydrateWindowPaneLayout,
  placeRestoredPanesOnceSynced,
}))

vi.mock('@/features/panes/lib/shown-chat-feeds', () => ({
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

  it.each([
    ['arms placing restored chat members', placeRestoredPanesOnceSynced, 'place'],
    ['hydrates the sidebar UI', hydrateSidebar, 'hydrateSidebar'],
  ])('%s after the layout', async (_name, step, label) => {
    const order: string[] = []
    hydrateWindowPaneLayout.mockImplementation(async () => order.push('layout'))
    step.mockImplementation(async () => order.push(label))

    await hydrateCriticalStores()

    expect(order).toEqual(['layout', label])
  })

  it('retires the storage earlier builds left behind', async () => {
    localStorage.setItem('crowbar:settings:editorEngine', '"monaco"')

    await hydrateCriticalStores()

    expect(localStorage.getItem('crowbar:settings:editorEngine')).toBeNull()
  })

  it('registers nothing with the desktop proxy where no remote host was ever paired', async () => {
    const invoke = vi.fn(async () => undefined)
    installDesktopProxy(invoke)

    await hydrateCriticalStores()

    expect(invoke).not.toHaveBeenCalled()
  })

  it('fails as it did when the layout read fails where no remote host was ever paired', async () => {
    const invoke = vi.fn(async () => undefined)
    installDesktopProxy(invoke)
    hydrateWindowPaneLayout.mockRejectedValueOnce(new Error(LAYOUT_FAILURE))

    await expect(hydrateCriticalStores()).rejects.toThrow(LAYOUT_FAILURE)

    expect(invoke).not.toHaveBeenCalled()
    expect(placeRestoredPanesOnceSynced).not.toHaveBeenCalled()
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
