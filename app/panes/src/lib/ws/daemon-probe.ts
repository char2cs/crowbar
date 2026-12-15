import { apiFetch } from '@/lib/api/fetch'
import { useDaemonHaltStore } from '@/features/window/stores/daemon-halt-store'
import { reportMigrating } from './connection-store'
import type { Migrating } from './migrating'

const KIND = { halted: 'halted', migrating: 'migrating' } as const

type DaemonHealthState =
  | { kind: typeof KIND.migrating; migrating: Migrating }
  | { kind: typeof KIND.halted; message: string }
  | null

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null
}

function migratingFrom(detail: Record<string, unknown>): Migrating {
  const { index, total, step } = detail
  const named = typeof index === 'number' && typeof total === 'number' && isRecord(step)
  if (!named) return { message: 'Crowbar is starting' }
  const name =
    typeof step.name === 'string' && step.name ? step.name : `step ${String(step.number)}`
  return {
    message: `Crowbar is upgrading its data (step ${index} of ${total}: ${name})`,
    step: { index, total, name },
  }
}

function daemonStateFromHealth(data: unknown): DaemonHealthState {
  if (!isRecord(data)) return null
  const detail = isRecord(data.detail) ? data.detail : {}
  if (data.status === KIND.halted) {
    const message = typeof detail.message === 'string' ? detail.message : ''
    return { kind: KIND.halted, message: message || 'the daemon halted without saying why' }
  }
  if (data.status === KIND.migrating) {
    return { kind: KIND.migrating, migrating: migratingFrom(detail) }
  }
  return null
}

const ONCE = { attempts: 1, baseDelayMs: 0, maxDelayMs: 0 }
const UNSHARED: RequestInit = { method: 'GET' }

class DaemonProbe {
  private opened = 0
  private inFlight: { sentAt: number; read: Promise<void> } | null = null

  noteSocketOpened(): void {
    this.opened++
  }

  probe(): Promise<void> {
    if (this.inFlight?.sentAt === this.opened) return this.inFlight.read
    const sentAt = this.opened
    const read: Promise<void> = this.readHealth(sentAt)
      .catch((err: unknown) => {
        if (import.meta.env.DEV) console.warn('daemon health probe failed:', err)
      })
      .finally(() => {
        if (this.inFlight?.read === read) this.inFlight = null
      })
    this.inFlight = { sentAt, read }
    return read
  }

  private async readHealth(sentAt: number): Promise<void> {
    const state = daemonStateFromHealth(await apiFetch<unknown>('/v1/health', UNSHARED, ONCE))
    if (sentAt !== this.opened) return
    if (state?.kind === KIND.migrating) reportMigrating(state.migrating)
    if (state?.kind === KIND.halted) useDaemonHaltStore.getState().halt(state.message)
  }
}

const daemonProbe = new DaemonProbe()

export function noteSocketOpened(): void {
  daemonProbe.noteSocketOpened()
}

export function probeDaemon(): Promise<void> {
  return daemonProbe.probe()
}
