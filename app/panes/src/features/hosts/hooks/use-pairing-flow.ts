import { useRef, useState } from 'react'
import { greetRemoteHost, probeRemoteFingerprint } from '@/lib/host/remote/remote-host-commands'
import { normalizeEndpoint } from '@/features/hosts/lib/transport/endpoint'
import {
  alreadyPairedReason,
  pairingFailureText,
  redeemPairingCode,
} from '@/features/hosts/lib/pairing/pairing'
import { localDaemonFingerprint } from '@/features/hosts/lib/pairing/device-access'
import { useHostConfigStore } from '@/features/hosts/host-config-store'
import type { CodeOutcome } from '@/features/hosts/types/device/code-outcome'
import type { PairingFlow } from '@/features/hosts/types/pairing/pairing-flow'
import type { PairingFlowOptions } from '@/features/hosts/types/pairing/pairing-flow-options'
import { PAIRING_STAGE } from '@/features/hosts/types/pairing/pairing-stage'

export const CODE_SHAPE_NOTICE = 'A pairing code is exactly 6 digits.'

export const CODE_LENGTH = 6
export const CODE_PATTERN = new RegExp(`^\\d{${CODE_LENGTH}}$`)
const NON_SLUG_CHARACTERS = /[^a-z0-9]+/g
const EDGE_DASHES = /^-+|-+$/g
const HOST_ID_SUFFIX_LENGTH = 8
const FALLBACK_SLUG = 'host'
const INVALID: CodeOutcome = 'invalid'

function makeHostId(name: string): string {
  const slug = name.trim().toLowerCase().replace(NON_SLUG_CHARACTERS, '-').replace(EDGE_DASHES, '')
  return `${slug || FALLBACK_SLUG}-${crypto.randomUUID().slice(0, HOST_ID_SUFFIX_LENGTH)}`
}

function usePairingFields() {
  const [stage, setStage] = useState<PairingFlow['stage']>(PAIRING_STAGE.address)
  const [name, setName] = useState('')
  const [address, setAddressValue] = useState('')
  const [fingerprint, setFingerprint] = useState('')
  const [code, setCodeValue] = useState('')
  const [turnedAway, setTurnedAway] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const hostId = useRef('')
  const dialed = useRef('')
  return {
    stage,
    name,
    address,
    fingerprint,
    code,
    turnedAway,
    error,
    setStage,
    setName,
    setAddressValue,
    setFingerprint,
    setCodeValue,
    setTurnedAway,
    setError,
    hostId,
    dialed,
  }
}

type PairingFields = ReturnType<typeof usePairingFields>

async function probeTarget(target: string) {
  const fingerprint = await probeRemoteFingerprint(target)
  const pairedReason = alreadyPairedReason(
    useHostConfigStore.getState().hosts,
    target,
    fingerprint,
    await localDaemonFingerprint(),
  )
  return { fingerprint, pairedReason }
}

async function dialTarget(
  fields: PairingFields,
  options: PairingFlowOptions,
  target: string,
  trimmedName: string,
) {
  fields.setError(null)
  options.onPendingChange('probe')
  try {
    const probe = await probeTarget(target)
    if (probe.pairedReason) return fields.setError(probe.pairedReason)
    fields.hostId.current = makeHostId(trimmedName)
    fields.dialed.current = target
    fields.setFingerprint(probe.fingerprint)
    fields.setStage(PAIRING_STAGE.fingerprint)
  } catch (err) {
    fields.setError(pairingFailureText(err, target, trimmedName))
  } finally {
    options.onPendingChange(null)
  }
}

async function submitAddress(
  fields: PairingFields,
  options: PairingFlowOptions,
  entered: { name: string; address: string },
) {
  fields.setName(entered.name)
  fields.setAddressValue(entered.address)
  const trimmedName = entered.name.trim()
  const incomplete = !trimmedName || !entered.address.trim()
  if (options.pending || incomplete) return
  const normalized = normalizeEndpoint(entered.address)
  if ('error' in normalized) return fields.setError(normalized.error)
  await dialTarget(fields, options, normalized.endpoint, trimmedName)
}

function changeAddress(fields: PairingFields, next: string) {
  fields.setAddressValue(next)
  if (next !== fields.address) fields.setError(null)
}

function changeCode(fields: PairingFields, next: string) {
  fields.setCodeValue(next)
  fields.setError(null)
  fields.setTurnedAway(false)
}

function refuseCode(fields: PairingFields, next: string) {
  fields.setCodeValue(next)
  fields.setError(null)
  fields.setTurnedAway(true)
}

async function greetConfirmed(fields: PairingFields) {
  const target = fields.dialed.current
  const name = fields.name.trim()
  try {
    await greetRemoteHost(target, fields.fingerprint)
  } catch (err) {
    if (fields.dialed.current !== target) return
    const words = pairingFailureText(err, target, name)
    fields.setError((answered) => answered ?? words)
  }
}

function confirmFingerprint(fields: PairingFields) {
  fields.setError(null)
  fields.setStage(PAIRING_STAGE.code)
  void greetConfirmed(fields)
}

function goBack(fields: PairingFields, options: PairingFlowOptions) {
  if (options.pending) return
  const previous =
    fields.stage === PAIRING_STAGE.code ? PAIRING_STAGE.fingerprint : PAIRING_STAGE.address
  if (previous === PAIRING_STAGE.address) fields.dialed.current = ''
  fields.setStage(previous)
}

async function redeemCode(
  fields: PairingFields,
  options: PairingFlowOptions,
  entered: string,
): Promise<CodeOutcome> {
  fields.setError(null)
  options.onPendingChange('pair')
  const name = fields.name.trim()
  const redemption = {
    hostId: fields.hostId.current,
    endpoint: fields.dialed.current,
    confirmedFingerprint: fields.fingerprint,
    code: entered,
    name,
  }
  try {
    await redeemPairingCode(redemption)
    options.onPaired(fields.hostId.current)
    return 'paired'
  } catch (err) {
    fields.setError(pairingFailureText(err, fields.dialed.current, name))
    return 'failed'
  } finally {
    options.onPendingChange(null)
  }
}

async function submitCode(
  fields: PairingFields,
  options: PairingFlowOptions,
  entered: string,
): Promise<CodeOutcome> {
  if (options.pending) return 'busy'
  if (fields.stage !== PAIRING_STAGE.code) return INVALID
  if (entered !== fields.code) changeCode(fields, entered)
  if (!CODE_PATTERN.test(entered)) {
    fields.setTurnedAway(true)
    return INVALID
  }
  return redeemCode(fields, options, entered)
}

export function usePairingFlow(options: PairingFlowOptions): PairingFlow {
  const fields = usePairingFields()
  return {
    stage: fields.stage,
    name: fields.name,
    address: fields.address,
    fingerprint: fields.fingerprint,
    code: fields.code,
    turnedAway: fields.turnedAway,
    error: fields.error,
    pending: options.pending,
    setName: fields.setName,
    setAddress: (next) => changeAddress(fields, next),
    setCode: (next) => changeCode(fields, next),
    refuseCode: (next) => refuseCode(fields, next),
    submitAddress: (entered = { name: fields.name, address: fields.address }) =>
      submitAddress(fields, options, entered),
    confirmFingerprint: () => confirmFingerprint(fields),
    back: () => goBack(fields, options),
    submitCode: (entered = fields.code) => submitCode(fields, options, entered),
  }
}
