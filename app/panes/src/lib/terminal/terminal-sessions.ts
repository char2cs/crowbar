import { createStore } from 'zustand'
import { apiFetch } from '@/lib/api/fetch'
import { problemOf } from '@/lib/errors/problem/problem'
import { TerminalConnection } from '@/lib/terminal/terminal-connection'

const sessions = createStore<{ bases: Readonly<Record<string, string>> }>()(() => ({ bases: {} }))

function rememberBase(sessionId: string, base: string): void {
  sessions.setState((s) => ({ bases: { ...s.bases, [sessionId]: base } }))
}

function takeBase(sessionId: string): string | undefined {
  const base = sessions.getState().bases[sessionId]
  sessions.setState((s) => {
    const bases = { ...s.bases }
    delete bases[sessionId]
    return { bases }
  })
  return base
}

interface SessionSummary {
  id: string
  status: string
}

export function openTerminal(sessionId: string, base: string): TerminalConnection {
  const connection = new TerminalConnection(
    sessionId,
    `${base}/${encodeURIComponent(sessionId)}/ws`,
  )
  rememberBase(sessionId, base)
  return connection
}

export async function terminalCreate(base: string, profileId?: string): Promise<string> {
  const { sessionId } = await apiFetch<{ sessionId: string }>(base, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(profileId ? { profileId } : {}),
  })
  rememberBase(sessionId, base)
  return sessionId
}

export async function terminalKill(sessionId: string): Promise<void> {
  const base = takeBase(sessionId)
  if (!base) return
  try {
    await apiFetch(`${base}/${encodeURIComponent(sessionId)}`, { method: 'DELETE' })
  } catch (err) {
    if (problemOf(err).code !== 'not_found') throw err
  }
}

export async function terminalListLive(base: string): Promise<string[]> {
  const list = await apiFetch<SessionSummary[]>(base)
  return list.flatMap((session) => (session.status === 'ended' ? [] : [session.id]))
}
