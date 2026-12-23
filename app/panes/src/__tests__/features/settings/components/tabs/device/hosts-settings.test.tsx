import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { act, fireEvent, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'

vi.mock('@/lib/host/remote/remote-host-commands', () => ({
  registerRemoteHost: vi.fn(async () => {}),
  unregisterRemoteHost: vi.fn(),
  forgetHostToken: vi.fn(),
  probeRemoteFingerprint: vi.fn(),
}))
vi.mock('@/lib/api/fetch', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/lib/api/fetch')>()),
  apiFetch: vi.fn(),
}))
const toastErrorFn = vi.fn()
const toastInfoFn = vi.fn()
vi.mock('@/features/window/stores/notice/toast-store', () => ({
  toast: {
    error: (...a: unknown[]) => toastErrorFn(...a),
    info: (...a: unknown[]) => toastInfoFn(...a),
  },
}))

import { apiFetch } from '@/lib/api/fetch'
import {
  unregisterRemoteHost,
  forgetHostToken,
  probeRemoteFingerprint,
} from '@/lib/host/remote/remote-host-commands'
import { useHostConfigStore } from '@/features/hosts/host-config-store'
import {
  destroyHostRuntime,
  getHostRuntime,
  getOrCreateHostRuntime,
} from '@/features/hosts/host-runtime-registry'
import {
  reportChannelOpened,
  reportChannelClosed,
  useConnectionStore,
} from '@/lib/ws/connection/connection-store'
import { HostsSettings } from '@/features/settings/components/tabs/device/hosts-settings'
import { PrimitiveDialogProvider } from '@/components/ui/dialog-host/primitive-dialog-provider'
import { proxyMarkerError } from '@/lib/api/errors'
import { startHostStatus } from '@/features/hosts/lib/probe/host-status'
import { useAgentProvidersStore } from '@/features/settings/stores/agent-providers-store'
import { ApiError } from '@/lib/errors/problem/api-error'
import type { Host } from '@/features/hosts/types/host'
import { pairRemoteHost, resetHostWorld } from '@/__tests__/__fixtures__/entities/remote-host'

const homelab: Host = {
  id: 'h1',
  name: 'homelab',
  endpoint: '10.0.0.2:3737',
  pairedFingerprint: 'x',
  clientId: 'c1',
}
const office: Host = { ...homelab, id: 'h2', name: 'office', clientId: 'c2' }
const trash = (name = 'homelab') => screen.getByRole('button', { name: `Revoke ${name}` })
const addHost = () => screen.getByRole('button', { name: 'Add host' })

async function askToRevoke(user: ReturnType<typeof userEvent.setup>, name = 'homelab') {
  trash(name).focus()
  await user.keyboard('{Enter}')
  await screen.findByRole('dialog')
}
async function rejectClientRequests(path: string) {
  if (!path.startsWith('/v1/clients/')) return
  throw new ApiError('the remote host is unreachable', 503, 'host_unreachable', { hostId: 'h1' })
}

const hosts = () => useHostConfigStore.getState().hosts.map((h) => h.id)
const DELETE = ['/v1/clients/c1', { method: 'DELETE' }, undefined, 'h1']
const deletes = () =>
  vi.mocked(apiFetch).mock.calls.filter((call) => call[0] === '/v1/clients/c1').length

function renderSettings(extra?: React.ReactNode) {
  return render(
    <PrimitiveDialogProvider>
      <HostsSettings />
      {extra}
    </PrimitiveDialogProvider>,
  )
}

async function revoke(name = 'homelab') {
  fireEvent.click(screen.getByRole('button', { name: `Revoke ${name}` }))
  fireEvent.click(await screen.findByRole('button', { name: 'Revoke' }))
}

const dialogGone = () => waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument())

beforeEach(() => {
  vi.stubGlobal('__TAURI_INTERNALS__', {})
  useHostConfigStore.setState({ hosts: [] })
  vi.mocked(apiFetch).mockReset().mockResolvedValue(undefined)
  vi.mocked(unregisterRemoteHost).mockReset()
  vi.mocked(forgetHostToken).mockReset()
  toastErrorFn.mockReset()
  toastInfoFn.mockReset()
})

describe('HostsSettings', () => {
  it('lists each host with its status as the app last saw it, and probes nothing itself', () => {
    useHostConfigStore.setState({ hosts: [homelab] })
    useConnectionStore.setState({ status: 'connected' })
    render(<HostsSettings />)
    const row = (id: string) =>
      screen.getByTestId(`host-status-${id}`).closest('[data-testid="host-row"]')!
    const address = () => screen.getByText(/^10\.0\.0\.2:3737/)

    for (const [status, words, tone] of [
      ['down', 'Offline', 'offline'],
      ['needs-repair', 'Needs pairing again', 'needs-attention'],
      ['unknown', 'Status unknown', 'unsettled'],
      ['probing', 'Checking…', 'unsettled'],
    ] as const) {
      act(() => getOrCreateHostRuntime('h1').getState().setStatus(status))
      expect(screen.getByTestId('host-status-h1')).toHaveAttribute('aria-label', words)
      expect(row('h1')).toHaveTextContent(`homelab10.0.0.2:3737 · ${words}`)
      expect(address()).toHaveAttribute('data-host-tone', tone)
    }
    act(() => getOrCreateHostRuntime('h1').getState().setStatus('up'))
    expect(row('h1')).toHaveTextContent(/^homelab10\.0\.0\.2:3737$/)
    expect(address()).toHaveAttribute('data-host-state', 'up')
    expect(row('local')).toHaveTextContent(/^LocalThis computer$/)
    expect(screen.getByTestId('host-status-local')).toHaveAttribute('data-host-state', 'up')
    expect(screen.getByText('This computer')).not.toHaveAttribute('data-host-tone')
    expect(apiFetch).not.toHaveBeenCalled()
    destroyHostRuntime('h1')
  })

  it('says when a host answers but none of its live streams is open', () => {
    useHostConfigStore.setState({ hosts: [homelab] })
    getOrCreateHostRuntime('h1').getState().setStatus('up')
    render(<HostsSettings />)
    const dot = screen.getByTestId('host-status-h1')
    const row = dot.closest('[data-testid="host-row"]')!
    expect(dot).toHaveAttribute('aria-label', 'Online')
    expect(row).not.toHaveTextContent('no live stream')

    act(() => reportChannelClosed('crowbar://h1/v1/projects', 'h1'))
    expect(dot).toHaveAttribute('aria-label', 'Online — no live stream')
    expect(row).toHaveTextContent('10.0.0.2:3737 · Online — no live stream')

    act(() => reportChannelOpened('crowbar://h1/v1/projects', 'h1'))
    expect(dot).toHaveAttribute('aria-label', 'Online')
    expect(row).not.toHaveTextContent('no live stream')

    act(() => {
      reportChannelClosed('crowbar://h1/v1/projects', 'h1')
      getHostRuntime('h1')!.getState().setStatus('down')
    })
    expect(dot).toHaveAttribute('aria-label', 'Offline')
    expect(row).not.toHaveTextContent('no live stream')
    useConnectionStore.setState(useConnectionStore.getInitialState())
    destroyHostRuntime('h1')
  })

  it('does not offer to revoke or remove the Local entry', () => {
    render(<HostsSettings />)
    const localRow = screen.getByText('Local').closest('[data-testid="host-row"]')
    expect(localRow?.querySelector('[aria-label*="revoke" i], [aria-label*="remove" i]')).toBeNull()
  })

  it('Add host refuses a host that is already paired, however its address is typed', async () => {
    useHostConfigStore.setState({ hosts: [homelab] })
    vi.mocked(probeRemoteFingerprint).mockResolvedValueOnce('SHA256:other')
    render(<HostsSettings />)
    fireEvent.click(screen.getByRole('button', { name: /add.*host/i }))
    fireEvent.change(screen.getByLabelText(/name/i), { target: { value: 'again' } })
    fireEvent.change(screen.getByLabelText(/address/i), { target: { value: 'https://10.0.0.2/' } })
    await act(async () => {
      fireEvent.click(screen.getByRole('button', { name: /continue/i }))
    })

    expect(screen.getByRole('dialog')).toHaveTextContent(
      'This address is already paired as homelab. Remove it in Settings → Hosts to pair it again.',
    )
    expect(screen.queryByRole('button', { name: /confirm fingerprint/i })).toBeNull()
  })

  it('opens a fresh add-host attempt each time, before the last has finished closing', async () => {
    vi.mocked(probeRemoteFingerprint).mockResolvedValueOnce('SHA256:aaaa')
    render(<HostsSettings />)
    const addHost = screen.getByRole('button', { name: /add.*host/i })
    fireEvent.click(addHost)
    fireEvent.change(screen.getByLabelText(/name/i), { target: { value: 'homelab' } })
    fireEvent.change(screen.getByLabelText(/address/i), { target: { value: '1.2.3.4:3737' } })
    fireEvent.click(screen.getByRole('button', { name: /continue/i }))
    fireEvent.click(await screen.findByRole('button', { name: /confirm fingerprint/i }))
    expect(screen.getByRole('group', { name: 'Pairing code' })).toBeInTheDocument()

    act(() => {
      fireEvent.click(screen.getByRole('button', { name: 'Close' }))
      fireEvent.click(addHost)
    })

    expect(screen.queryByRole('group', { name: 'Pairing code' })).toBeNull()
    expect(screen.getByLabelText(/name/i)).toHaveValue('')
    expect(screen.queryByText('SHA256:aaaa')).toBeNull()
  })

  it('a confirmed revoke calls the daemon DELETE first, then local cleanup, then drops the row', async () => {
    useHostConfigStore.setState({ hosts: [homelab] })
    renderSettings()
    await revoke()
    await waitFor(() => expect(hosts()).toEqual([]))
    expect(apiFetch).toHaveBeenCalledWith(...DELETE)
    expect(unregisterRemoteHost).toHaveBeenCalledWith('h1')
    expect(forgetHostToken).toHaveBeenCalledWith('h1')
  })

  it.each(['{Enter}', '{Escape}'])(
    'asks before revoking, starting on Keep it: %s keeps the host and asks it nothing',
    async (key) => {
      useHostConfigStore.setState({ hosts: [homelab] })
      const user = userEvent.setup()
      renderSettings()

      await user.click(screen.getByRole('button', { name: 'Revoke homelab' }))

      const dialog = await screen.findByRole('dialog')
      expect(dialog).toHaveTextContent('Revoke homelab?')
      expect(dialog).toHaveTextContent(
        'To use it again you’ll need a new code from Settings → Devices on it (or crowbar pair on a headless host).',
      )
      await waitFor(() => expect(screen.getByRole('button', { name: 'Keep it' })).toHaveFocus())
      await user.keyboard(key)
      await dialogGone()
      expect(apiFetch).not.toHaveBeenCalled()
      expect(hosts()).toEqual(['h1'])
      expect(screen.getByRole('button', { name: 'Revoke homelab' })).toBeEnabled()
    },
  )

  it('marks each host’s trash unavailable while its own revoke is out', async () => {
    useHostConfigStore.setState({ hosts: [homelab, { ...homelab, id: 'h2', name: 'office' }] })
    vi.mocked(apiFetch).mockReturnValue(new Promise(() => {}))
    renderSettings()

    await revoke('homelab')
    await revoke('office')

    await waitFor(() => expect(apiFetch).toHaveBeenCalledTimes(2))
    expect(screen.getByRole('button', { name: 'Revoke homelab' })).toHaveAttribute('aria-disabled')
    expect(screen.getByRole('button', { name: 'Revoke office' })).toHaveAttribute('aria-disabled')
  })
})

describe('revoking a host the app is using', () => {
  let stops: Array<() => void> = []

  beforeEach(() => {
    resetHostWorld()
    pairRemoteHost('h1')
    stops = [startHostStatus()]
    useAgentProvidersStore.setState({ remote: { h1: [] } })
  })

  afterEach(() => {
    stops.forEach((stop) => stop())
    destroyHostRuntime('h1')
    useAgentProvidersStore.setState({ remote: {} })
    resetHostWorld()
  })

  it('takes the host’s status and providers with it', async () => {
    renderSettings()
    await revoke('h1')

    await waitFor(() => expect(useHostConfigStore.getState().hosts).toEqual([]))
    expect(getHostRuntime('h1')).toBeUndefined()
    expect(useAgentProvidersStore.getState().remote).toEqual({})
  })

  it('a revoke that cannot reach the host asks first, and kept, changes nothing here', async () => {
    vi.mocked(apiFetch).mockImplementation(rejectClientRequests)

    renderSettings()
    await revoke('h1')

    expect(await screen.findByText(/h1 will still list this computer as paired/)).toBeVisible()
    fireEvent.click(screen.getByRole('button', { name: 'Keep it' }))
    await dialogGone()
    expect(hosts()).toEqual(['h1'])
    expect(getHostRuntime('h1')).toBeDefined()
    expect(useAgentProvidersStore.getState().remote).toEqual({ h1: [] })
    expect(unregisterRemoteHost).not.toHaveBeenCalled()
    expect(forgetHostToken).not.toHaveBeenCalled()
  })
})

describe('revoking a host when something fails', () => {
  async function answerThrough(status: number, body: string) {
    const actual = await vi.importActual<typeof import('@/lib/api/fetch')>('@/lib/api/fetch')
    vi.mocked(apiFetch).mockImplementation(actual.apiFetch)
    const fetch = vi.fn(async () => new Response(body, { status }))
    vi.stubGlobal('fetch', fetch)
    return fetch
  }

  beforeEach(() => {
    useHostConfigStore.setState({ hosts: [homelab] })
    getOrCreateHostRuntime('h1').getState().setStatus('up')
  })

  afterEach(() => {
    vi.restoreAllMocks()
    useHostConfigStore.setState({ hosts: [] })
  })

  it.each([
    ['the proxy registry', () => vi.mocked(unregisterRemoteHost)],
    ['the keychain', () => vi.mocked(forgetHostToken)],
  ])('removes a revoked host even when %s cannot be cleared, and says so', async (_, step) => {
    const consoleError = vi.spyOn(console, 'error').mockImplementation(() => {})
    step().mockRejectedValueOnce(new Error('keychain locked'))

    renderSettings()
    await revoke()

    await waitFor(() => expect(hosts()).toEqual([]))
    expect(apiFetch).toHaveBeenCalledWith(...DELETE)
    expect(unregisterRemoteHost).toHaveBeenCalledWith('h1')
    expect(forgetHostToken).toHaveBeenCalledWith('h1')
    expect(toastErrorFn).toHaveBeenCalledExactlyOnceWith(
      expect.stringContaining('Removed homelab'),
      expect.stringContaining('details are in the log'),
    )
    expect(consoleError).toHaveBeenCalled()
  })

  it.each([
    ['cannot reach it', proxyMarkerError('host-unreachable', 'h1'), 'Can’t reach homelab'],
    [
      'finds its identity changed',
      proxyMarkerError('host-identity-changed', 'h1'),
      'homelab’s identity changed',
    ],
  ])(
    'asks before removing a host the revoke %s, then revokes nothing twice',
    async (_, err, title) => {
      vi.mocked(apiFetch).mockRejectedValue(err)

      renderSettings()
      await revoke()

      const dialog = await screen.findByRole('dialog')
      expect(dialog).toHaveTextContent(title)
      expect(dialog).toHaveTextContent(
        'This computer forgets its key now, so nothing here can use it.',
      )
      expect(dialog).toHaveTextContent(/will still list this computer as paired/)
      expect(dialog).not.toHaveTextContent(/until it is revoked/)
      fireEvent.click(screen.getByRole('button', { name: 'Remove anyway' }))

      await waitFor(() => expect(hosts()).toEqual([]))
      expect(deletes()).toBe(1)
      expect(forgetHostToken).toHaveBeenCalledWith('h1')
    },
  )

  it('names the endpoint whose identity changed', async () => {
    vi.mocked(apiFetch).mockRejectedValue(proxyMarkerError('host-identity-changed', 'h1'))

    renderSettings()
    await revoke()

    expect(await screen.findByRole('dialog')).toHaveTextContent('10.0.0.2:3737')
  })

  it('removes a host that already refuses this computer (its 401) without asking, and says so', async () => {
    await answerThrough(401, '{"success":false,"error":"client is not paired"}')

    renderSettings()
    await revoke()

    await waitFor(() => expect(hosts()).toEqual([]))
    expect(deletes()).toBe(1)
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
    expect(toastInfoFn).toHaveBeenCalledExactlyOnceWith('Removed homelab', expect.any(String))
    expect(forgetHostToken).toHaveBeenCalledWith('h1')
  })

  it('asks before removing a host this computer holds no key for, and says it stays paired there', async () => {
    const fetch = await answerThrough(401, 'no stored credential for this host — pair it again')

    renderSettings()
    await revoke()

    const dialog = await screen.findByRole('dialog')
    expect(dialog).toHaveTextContent('This computer holds no key for homelab')
    expect(dialog).toHaveTextContent('homelab will still list this computer as paired.')
    expect(dialog).not.toHaveTextContent(/nothing left to revoke|forgets its key/)
    fireEvent.click(screen.getByRole('button', { name: 'Keep it' }))
    await dialogGone()
    expect(hosts()).toEqual(['h1'])
    expect(fetch).toHaveBeenCalledOnce()
    expect(toastInfoFn).not.toHaveBeenCalled()
  })

  it.each([
    ['the keychain refused the token (proxy 500)', 500, 'token lookup failed', 'error (500)'],
    ['the host never answered (proxy 504)', 504, 'request timed out', 'error (504)'],
    ['the connection dropped (proxy 502)', 502, 'crowbar proxy error: reset', 'error (502)'],
    ['the proxy lost the host (502)', 502, 'unknown remote host h1', 'error (502)'],
    [
      'the daemon could not record it (500)',
      500,
      '{"success":false,"error":"database is locked"}',
      'database is locked',
    ],
    [
      'the daemon has no such client (404)',
      404,
      '{"success":false,"error":"client not found"}',
      'client not found',
    ],
  ])(
    'asks before removing a host when %s, with a readable reason',
    async (_, status, body, reason) => {
      const fetch = await answerThrough(status, body)

      renderSettings()
      await revoke()

      const dialog = await screen.findByRole('dialog')
      expect(dialog).toHaveTextContent('Couldn’t revoke homelab')
      const said = reason.startsWith('error') ? `homelab returned an ${reason}` : reason
      expect(dialog).toHaveTextContent(`The revoke failed: ${said}.`)
      expect(dialog).not.toHaveTextContent(/\bh1\b|\b\d{3} \./)
      fireEvent.click(screen.getByRole('button', { name: 'Remove anyway' }))

      await waitFor(() => expect(hosts()).toEqual([]))
      expect(fetch).toHaveBeenCalledOnce()
      expect(forgetHostToken).toHaveBeenCalledWith('h1')
    },
  )

  it('keeps a host whose revoke failed unless told otherwise: Keep it is first, Enter keeps', async () => {
    vi.mocked(apiFetch).mockRejectedValue(
      new ApiError('database is locked', 500, undefined, { hostId: 'h1' }),
    )
    const user = userEvent.setup()

    renderSettings()
    await revoke()

    await screen.findByRole('button', { name: 'Remove anyway' })
    await waitFor(() => expect(screen.getByRole('button', { name: 'Keep it' })).toHaveFocus())
    await user.keyboard('{Enter}')
    await dialogGone()
    expect(hosts()).toEqual(['h1'])
    expect(deletes()).toBe(1)
    expect(unregisterRemoteHost).not.toHaveBeenCalled()
    expect(forgetHostToken).not.toHaveBeenCalled()
    expect(toastErrorFn).not.toHaveBeenCalled()
  })
})

describe('focus while revoking a host', () => {
  beforeEach(() => {
    useHostConfigStore.setState({ hosts: [homelab, office] })
    vi.mocked(apiFetch).mockReset().mockResolvedValue(undefined)
  })

  it.each(['{Enter}', '{Escape}'])(
    'returns to the trash button when %s keeps the host',
    async (key) => {
      const user = userEvent.setup()
      renderSettings()
      await askToRevoke(user)
      await waitFor(() => expect(screen.getByRole('button', { name: 'Keep it' })).toHaveFocus())

      await user.keyboard(key)

      await dialogGone()
      await waitFor(() => expect(trash()).toHaveFocus())
      expect(apiFetch).not.toHaveBeenCalled()
    },
  )

  it('returns to the trash button when the user keeps a host whose revoke failed', async () => {
    vi.mocked(apiFetch).mockRejectedValue(
      new ApiError('database is locked', 500, undefined, { hostId: 'h1' }),
    )
    const user = userEvent.setup()
    renderSettings()
    await askToRevoke(user)
    await user.click(screen.getByRole('button', { name: 'Revoke' }))
    await screen.findByRole('button', { name: 'Remove anyway' })
    await waitFor(() => expect(screen.getByRole('button', { name: 'Keep it' })).toHaveFocus())

    await user.keyboard('{Enter}')

    await dialogGone()
    await waitFor(() => expect(trash()).toHaveFocus())
    expect(useHostConfigStore.getState().hosts).toHaveLength(2)
  })

  it('moves to Add host once the revoked host’s row is gone', async () => {
    const user = userEvent.setup()
    renderSettings()
    await askToRevoke(user)

    await user.click(screen.getByRole('button', { name: 'Revoke' }))

    await waitFor(() => expect(screen.queryByRole('button', { name: 'Revoke homelab' })).toBeNull())
    await waitFor(() => expect(addHost()).toHaveFocus())
  })

  it('keeps a trash focusable but unavailable while its request is out, and asks nothing more of it', async () => {
    vi.mocked(apiFetch).mockReturnValue(new Promise(() => {}))
    const user = userEvent.setup()
    renderSettings()
    await askToRevoke(user)
    await user.click(screen.getByRole('button', { name: 'Revoke' }))
    await waitFor(() => expect(apiFetch).toHaveBeenCalledTimes(1))

    await waitFor(() => expect(trash()).toHaveAttribute('aria-disabled', 'true'))
    expect(trash()).toBeEnabled()
    expect(trash('office')).not.toHaveAttribute('aria-disabled')
    fireEvent.click(trash())

    expect(screen.queryByRole('dialog')).toBeNull()
    expect(apiFetch).toHaveBeenCalledTimes(1)
  })

  it('does not take focus from an Add host dialog opened while the request was out', async () => {
    let answer!: () => void
    vi.mocked(apiFetch).mockReturnValue(new Promise<void>((resolve) => (answer = resolve)))
    const user = userEvent.setup()
    renderSettings()
    await askToRevoke(user)
    await user.click(screen.getByRole('button', { name: 'Revoke' }))
    await waitFor(() => expect(apiFetch).toHaveBeenCalledTimes(1))
    await user.click(addHost())
    const name = await screen.findByLabelText('Name')
    await user.click(name)

    answer()

    await waitFor(() => expect(useHostConfigStore.getState().hosts).toHaveLength(1))
    expect(name).toHaveFocus()
  })
})
