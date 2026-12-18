import { apiFetch } from '@/lib/api/fetch'
import { problemOf } from '@/lib/errors/problem/problem'
import { TerminalConnection } from '@/lib/terminal/terminal-connection'

const sessionBases = new Map<string, string>()

interface SessionSummary {
  id: string
  status: string
}

export function openTerminal(sessionId: string, base: string): TerminalConnection {
  const connection = new TerminalConnection(
    sessionId,
    `${base}/${encodeURIComponent(sessionId)}/ws`,
  )
  sessionBases.set(sessionId, base)
  return connection
}

export async function terminalCreate(base: string, profileId?: string): Promise<string> {
  const { sessionId } = await apiFetch<{ sessionId: string }>(base, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(profileId ? { profileId } : {}),
  })
  sessionBases.set(sessionId, base)
  return sessionId
}

export async function terminalKill(sessionId: string): Promise<void> {
  const base = sessionBases.get(sessionId)
  sessionBases.delete(sessionId)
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
