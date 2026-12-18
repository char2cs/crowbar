import { useCallback, useEffect, useState } from 'react'
import {
  getDeviceAccess,
  listPairedDevices,
  mintPairingOffer,
  revokeDevice,
  setDeviceAccess,
} from '@/features/hosts/lib/pairing/device-access'
import type { PairingOffer } from '@/features/hosts/types/pairing/pairing-offer'
import type { PairedDevice } from '@/features/hosts/types/device/paired-device'
import type { DeviceAccess } from '@/features/hosts/types/device/device-access'
import { ApiError } from '@/lib/errors/problem/api-error'
import { userWords } from '@/lib/errors/report'

const wording = (err: unknown): string => userWords(err, String(err)) ?? 'Something went wrong.'

const NOT_THE_OWNER =
  'Device connections can only be changed on the computer this instance runs on.'

const LOADING = 'loading'
const HTTP_FORBIDDEN = 403

type Load = { status: typeof LOADING } | { status: 'failed'; why: string } | { status: 'ready' }

interface DeviceAccessView {
  load: Load
  access: DeviceAccess | null
  devices: PairedDevice[]
  setEnabled: (enabled: boolean, address: string) => Promise<string | null>
  addDevice: () => Promise<PairingOffer>
  revoke: (id: string) => Promise<string | null>
  refreshDevices: () => Promise<string | null>
  retry: () => void
}

interface LoadSinks {
  setLoad: (load: Load) => void
  setAccess: (access: DeviceAccess) => void
  setDevices: (devices: PairedDevice[]) => void
}

function loadDeviceAccess(hostId: string, sinks: LoadSinks): () => void {
  let current = true
  sinks.setLoad({ status: LOADING })
  Promise.all([getDeviceAccess(hostId), listPairedDevices(hostId)]).then(
    ([access, devices]) => {
      if (!current) return
      sinks.setAccess(access)
      sinks.setDevices(devices)
      sinks.setLoad({ status: 'ready' })
    },
    (err: unknown) => {
      if (current) sinks.setLoad({ status: 'failed', why: wording(err) })
    },
  )
  return () => {
    current = false
  }
}

function setEnabledFailureWords(err: unknown): string {
  return err instanceof ApiError && err.status === HTTP_FORBIDDEN ? NOT_THE_OWNER : wording(err)
}

async function attempt(
  action: () => Promise<void>,
  failureWords: (err: unknown) => string = wording,
): Promise<string | null> {
  try {
    await action()
    return null
  } catch (err) {
    return failureWords(err)
  }
}

export function useDeviceAccess(hostId: string): DeviceAccessView {
  const [load, setLoad] = useState<Load>({ status: LOADING })
  const [access, setAccess] = useState<DeviceAccess | null>(null)
  const [devices, setDevices] = useState<PairedDevice[]>([])
  const [attemptCount, setAttemptCount] = useState(0)

  useEffect(
    () => loadDeviceAccess(hostId, { setLoad, setAccess, setDevices }),
    [hostId, attemptCount],
  )

  const setEnabled = useCallback(
    (enabled: boolean, address: string) =>
      attempt(
        async () =>
          setAccess(await setDeviceAccess(hostId, enabled ? { enabled, address } : { enabled })),
        setEnabledFailureWords,
      ),
    [hostId],
  )

  const refreshDevices = useCallback(
    () => attempt(async () => setDevices(await listPairedDevices(hostId))),
    [hostId],
  )

  const revoke = useCallback(
    (id: string) =>
      attempt(async () => {
        await revokeDevice(hostId, id)
        setDevices(await listPairedDevices(hostId))
      }),
    [hostId],
  )

  const addDevice = useCallback(() => mintPairingOffer(hostId), [hostId])
  const retry = useCallback(() => setAttemptCount((n) => n + 1), [])
  return { load, access, devices, setEnabled, addDevice, revoke, refreshDevices, retry }
}
