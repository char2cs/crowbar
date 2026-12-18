import { loadReconnect, clearReconnect } from '../../lib/session/terminal-reconnect-map'
import type { ResolvedTerminal } from './resolved-terminal'

interface ResolveArgs {
  workspaceId: string
  tabSessionId: string
  storeConnectionId: string | undefined
  listLiveSessions: () => Promise<string[]>
  createTerminal: () => Promise<string>
  attachOnly?: boolean
}

async function listLive(list: () => Promise<string[]>): Promise<string[] | null> {
  try {
    return await list()
  } catch {
    return null
  }
}

async function resolveBound(args: ResolveArgs, bound: string): Promise<ResolvedTerminal> {
  const live = await listLive(args.listLiveSessions)
  if (live === null) return { unknown: true }
  if (live.includes(bound)) return { sessionId: bound, created: false }
  clearReconnect(args.workspaceId, args.tabSessionId)
  return { gone: true }
}

export async function resolveTerminalSession(args: ResolveArgs): Promise<ResolvedTerminal> {
  const bound = args.attachOnly
    ? args.tabSessionId
    : (args.storeConnectionId ?? loadReconnect(args.workspaceId, args.tabSessionId))
  if (bound) return resolveBound(args, bound)
  return { sessionId: await args.createTerminal(), created: true }
}
