import { useEffect, useRef, useState } from 'react'
import { openTerminal, terminalCreate, terminalListLive } from '@/lib/terminal/terminal-sessions'
import type { TerminalConnection } from '@/lib/terminal/terminal-connection'
import {
  chatTerminalsBaseForWorkspace,
  terminalsBaseForWorkspace,
} from '@/lib/workspace/scope/workspace-scope-url'
import { toast } from '@/features/window/stores/notice/toast-store'
import {
  hostIdForWorkspace,
  isHostResolved,
  subscribeHostResolution,
} from '@/lib/host/host-resolve'
import { reportHostFailure } from '@/features/hosts/lib/failure/host-failures'
import { toastHostFailure } from '@/features/hosts/lib/failure/host-failure-notice'
import { onHostUp } from '@/features/hosts/lib/probe/host-status'
import { resolveTerminalSession } from '../../components/connection/resolve-terminal-connection'
import type { ResolvedTerminal } from '../../components/connection/resolved-terminal'
import { saveReconnect } from '../../lib/session/terminal-reconnect-map'
import { useTerminalStore } from '../../stores/terminal-store'
import type { Terminal } from '../../types/terminal'
import type { TerminalAttachment } from './terminal-attachment'

const ATTACH_FAILED = '[terminal] attach failed:'
const UNAVAILABLE_TITLE = 'Terminal unavailable'
const UNAVAILABLE_DETAIL = 'Could not start the terminal. Try reopening the tab.'

interface UseTerminalAttachmentOptions {
  sessionId: string
  workspaceId: string
  chatId?: string
  attachOnly: boolean
  enabled: boolean
  onEnded: (sessionId: string) => void
}

interface AttacherParams {
  sessionId: string
  workspaceId: string
  chatId?: string
  attachOnly: boolean
  notifyEnded: () => void
}

interface Target {
  hostId: string
  base: string
}

type Existing = Partial<Terminal> | undefined

const detached = (): TerminalAttachment => ({ connection: null, created: false })

function reportUnavailable(): void {
  toast.error(UNAVAILABLE_TITLE, UNAVAILABLE_DETAIL)
}

function failedResolve(err: unknown): null {
  console.error(ATTACH_FAILED, err)
  if (!toastHostFailure(err)) reportUnavailable()
  return null
}

function listLiveSessions(base: string): Promise<string[]> {
  return terminalListLive(base).catch((err: unknown) => {
    reportHostFailure(err)
    throw err
  })
}

function openConnection(sessionId: string, base: string): TerminalConnection | null {
  try {
    return openTerminal(sessionId, base)
  } catch (err) {
    console.error(ATTACH_FAILED, err)
    reportUnavailable()
    return null
  }
}

class TerminalAttacher {
  private generation = 0
  private current: TerminalConnection | null = null
  private stopWatching: (() => void) | null = null

  constructor(
    private readonly params: AttacherParams,
    private readonly publish: (attachment: TerminalAttachment) => void,
  ) {}

  start(): void {
    void this.attach()
  }

  dispose(): void {
    this.generation++
    this.stopWatching?.()
    this.current?.close()
    this.current = null
    this.publish(detached())
  }

  private release(): void {
    this.stopWatching?.()
    this.stopWatching = null
  }

  private resolved(): boolean {
    return isHostResolved({ wsId: this.params.workspaceId })
  }

  private address(): Target | null {
    const { workspaceId, chatId } = this.params
    try {
      const hostId = hostIdForWorkspace(workspaceId)
      const base = chatId
        ? chatTerminalsBaseForWorkspace(workspaceId, chatId)
        : terminalsBaseForWorkspace(workspaceId)
      return { hostId, base }
    } catch (err) {
      console.error('[terminal] cannot address the terminal:', err)
      return null
    }
  }

  private resolve(base: string, existing: Existing): Promise<ResolvedTerminal | null> {
    const { workspaceId, sessionId, attachOnly } = this.params
    return resolveTerminalSession({
      workspaceId,
      tabSessionId: sessionId,
      storeConnectionId: existing?.connectionId,
      listLiveSessions: () => listLiveSessions(base),
      createTerminal: () => terminalCreate(base, existing?.profileId),
      attachOnly,
    }).catch(failedResolve)
  }

  private record(result: ResolvedTerminal, mine: number, existing: Existing): void {
    if (!('sessionId' in result)) return
    const { workspaceId, sessionId } = this.params
    const recorded = useTerminalStore.getState().getSession(sessionId)?.connectionId
    if (mine !== this.generation && recorded !== existing?.connectionId) return
    useTerminalStore.getState().updateSession(sessionId, { connectionId: result.sessionId })
    saveReconnect(workspaceId, sessionId, result.sessionId)
  }

  private async attach(): Promise<void> {
    const mine = ++this.generation
    this.release()
    if (!this.resolved()) {
      this.stopWatching = subscribeHostResolution(this.params.workspaceId, () =>
        this.retryResolved(),
      )
      return
    }
    const target = this.address()
    if (!target) return
    const existing = useTerminalStore.getState().getSession(this.params.sessionId)
    const result = await this.resolve(target.base, existing)
    if (!result) return
    this.record(result, mine, existing)
    if (mine !== this.generation) return
    this.settle(result, target)
  }

  private retryResolved(): void {
    if (this.resolved()) void this.attach()
  }

  private settle(result: ResolvedTerminal, target: Target): void {
    if (!this.resolved()) return void this.attach()
    if ('unknown' in result) {
      this.stopWatching = onHostUp(target.hostId, () => void this.attach())
      return
    }
    if ('gone' in result) return this.params.notifyEnded()
    this.connect(result, target.base)
  }

  private connect(result: { sessionId: string; created: boolean }, base: string): void {
    const connection = openConnection(result.sessionId, base)
    if (!connection) return
    this.current = connection
    connection.onDrop(() => this.reattach(connection))
    this.stopWatching = subscribeHostResolution(this.params.workspaceId, () =>
      this.hostLost(connection),
    )
    this.publish({ connection, created: result.created })
  }

  private reattach(connection: TerminalConnection): void {
    if (this.current !== connection) return
    this.current = null
    this.publish(detached())
    void this.attach()
  }

  private hostLost(connection: TerminalConnection): void {
    if (this.current !== connection || this.resolved()) return
    this.current = null
    connection.close()
    this.publish(detached())
    void this.attach()
  }
}

export function useTerminalAttachment({
  sessionId,
  workspaceId,
  chatId,
  attachOnly,
  enabled,
  onEnded,
}: UseTerminalAttachmentOptions): TerminalAttachment {
  const [attachment, setAttachment] = useState<TerminalAttachment>(detached)
  const onEndedRef = useRef(onEnded)
  useEffect(() => {
    onEndedRef.current = onEnded
  }, [onEnded])

  useEffect(() => {
    if (!enabled) return
    const notifyEnded = () => onEndedRef.current(sessionId)
    const attacher = new TerminalAttacher(
      { sessionId, workspaceId, chatId, attachOnly, notifyEnded },
      setAttachment,
    )
    attacher.start()
    return () => attacher.dispose()
  }, [enabled, sessionId, workspaceId, chatId, attachOnly])

  return attachment
}
