import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import {
  forgetHostToken,
  greetRemoteHost,
  pairRemoteHost,
  probeRemoteFingerprint,
  registerRemoteHost,
  unregisterRemoteHost,
} from '@/lib/host/remote/remote-host-commands'

const FINGERPRINT = 'SHA256:aaaa bbbb cccc dddd eeee ffff'
const ENDPOINT = '1.2.3.4:3737'

const CASES: Array<[string, () => Promise<unknown>, string, Record<string, unknown>, unknown]> = [
  [
    'registerRemoteHost',
    () => registerRemoteHost('host-1', ENDPOINT),
    'register_remote_host',
    { hostId: 'host-1', endpoint: ENDPOINT },
    undefined,
  ],
  [
    'unregisterRemoteHost',
    () => unregisterRemoteHost('host-1'),
    'unregister_remote_host',
    { hostId: 'host-1' },
    undefined,
  ],
  [
    'forgetHostToken',
    () => forgetHostToken('host-1'),
    'forget_host_token',
    { hostId: 'host-1' },
    undefined,
  ],
  [
    'probeRemoteFingerprint',
    () => probeRemoteFingerprint(ENDPOINT),
    'probe_remote_fingerprint',
    { endpoint: ENDPOINT },
    FINGERPRINT,
  ],
  [
    'greetRemoteHost',
    () => greetRemoteHost(ENDPOINT, FINGERPRINT),
    'greet_remote_host',
    { endpoint: ENDPOINT, fingerprint: FINGERPRINT },
    undefined,
  ],
  [
    'pairRemoteHost',
    () =>
      pairRemoteHost({
        hostId: 'host-1',
        endpoint: ENDPOINT,
        fingerprint: FINGERPRINT,
        code: '123456',
        name: 'my-device',
      }),
    'pair_remote_host',
    {
      hostId: 'host-1',
      endpoint: ENDPOINT,
      fingerprint: FINGERPRINT,
      code: '123456',
      name: 'my-device',
    },
    'client-7',
  ],
]

describe('remote host commands', () => {
  const invoke = vi.fn()

  beforeEach(() => {
    invoke.mockReset()
    vi.stubGlobal('__TAURI_INTERNALS__', { invoke })
  })
  afterEach(() => vi.unstubAllGlobals())

  it.each(CASES)(
    '%s invokes its command and returns the result',
    async (_name, call, command, args, result) => {
      invoke.mockResolvedValueOnce(result)
      await expect(call()).resolves.toBe(result)
      expect(invoke).toHaveBeenCalledExactlyOnceWith(command, args)
    },
  )
})
