import { useCallback, useMemo, useState, type ReactNode } from 'react'
import { useStore } from 'zustand'
import { extensionStore } from '@/core/entities/extension/extension-store'
import { useShownChatId } from '@/features/agent/hooks/chat/use-chat-entity'
import { ThreadNoticesProvider } from '@/features/agent/transcript/rows/thread-notices-provider'
import { useThreadPlace } from '@/features/window/lib/thread-place'
import { runAction } from '@/lib/api/extension/run-action'
import { report, UNREACHED } from '@/lib/errors/report'
import type { SlotNotice } from '@/sdk/slot/footer/slot-notice'
import { actionKey, pushedNotices } from './pushed-notices'

interface PushedThreadNoticesProps {
  chatId: string
  runnerId: string
  children: ReactNode
}

interface Place {
  spaceId: string
  threadId: string
}

function without(held: readonly string[], key: string): string[] {
  return held.filter((other) => other !== key)
}

function useNoticeActions({ spaceId, threadId }: Place) {
  const [running, setRunning] = useState<readonly string[]>([])
  const run = useCallback(
    (extensionId: string, action: string, params?: Record<string, string>) => {
      const key = actionKey(extensionId, action, params)
      setRunning((held) => [...held, key])
      const release = () => setRunning((held) => without(held, key))
      const call = { extensionId, action, origin: 'user' as const, spaceId, threadId }
      void runAction({ ...call, values: params })
        .catch((err: unknown) =>
          report(err, { action: `Failed to run ${action}`, fallback: UNREACHED }),
        )
        .finally(release)
    },
    [spaceId, threadId],
  )
  return { running, run }
}

function offered(pushed: SlotNotice[], running: readonly string[]): SlotNotice[] {
  const busy = new Set(running)
  return pushed.map((notice) => {
    const key = actionKey(notice.extensionId, notice.action, notice.params)
    return busy.has(key) ? { ...notice, action: undefined } : notice
  })
}

type Run = ReturnType<typeof useNoticeActions>['run']

const stopListening = () => undefined

function clientOf(notices: SlotNotice[], run: Run) {
  return { threadNotices: () => notices, onThreadNotices: () => stopListening, slotAction: run }
}

export function PushedThreadNotices({ chatId, runnerId, children }: PushedThreadNoticesProps) {
  const threadId = useShownChatId(runnerId, chatId)
  const { hostId, spaceId } = useThreadPlace(threadId)
  const held = useStore(extensionStore, (s) => s.hosts[hostId]?.spaces[spaceId]?.thread?.[threadId])
  const { running, run } = useNoticeActions({ spaceId, threadId })
  const notices = useMemo(() => offered(pushedNotices(held), running), [held, running])
  const client = useMemo(() => clientOf(notices, run), [notices, run])
  return <ThreadNoticesProvider client={client}>{children}</ThreadNoticesProvider>
}
