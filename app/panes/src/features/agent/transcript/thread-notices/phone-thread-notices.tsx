import { useCallback, useMemo, useState, type ReactNode } from 'react'
import { useStore } from 'zustand'
import { extensionStore } from '@/core/entities/extension/extension-store'
import { useShownChatId } from '@/features/agent/pane/state/use-pane-state'
import { ThreadNoticesProvider } from '@/features/agent/transcript/rows/thread-notices-provider'
import { useThreadPlace } from '@/features/window/lib/thread-branch'
import { runAction } from '@/lib/api/extension/run-action'
import { report, UNREACHED } from '@/lib/errors/report'
import type { SlotNotice } from '@/sdk/slot/footer/slot-notice'
import { actionKey, pushedNotices } from './pushed-notices'

interface PhoneThreadNoticesProps {
  chatId: string
  runnerId: string
  children: ReactNode
}

interface Place {
  spaceId: string
  threadId: string
}

function useNoticeActions({ spaceId, threadId }: Place) {
  const [running, setRunning] = useState<readonly string[]>([])
  const run = useCallback(
    (extensionId: string, action: string, params?: Record<string, string>) => {
      const key = actionKey(extensionId, action, params)
      setRunning((held) => [...held, key])
      const call = { extensionId, action, origin: 'user' as const, spaceId, threadId }
      void runAction({ ...call, values: params })
        .catch((err: unknown) =>
          report(err, { action: `Failed to run ${action}`, fallback: UNREACHED }),
        )
        .finally(() => setRunning((held) => held.filter((other) => other !== key)))
    },
    [spaceId, threadId],
  )
  return { running, run }
}

function offered(pushed: SlotNotice[], running: readonly string[]): SlotNotice[] {
  return pushed.map((notice) => {
    const key = actionKey(notice.extensionId, notice.action, notice.params)
    return running.includes(key) ? { ...notice, action: undefined } : notice
  })
}

export function PhoneThreadNotices({ chatId, runnerId, children }: PhoneThreadNoticesProps) {
  const threadId = useShownChatId(runnerId, chatId)
  const { hostId, spaceId } = useThreadPlace(threadId)
  const held = useStore(extensionStore, (s) => s.hosts[hostId]?.spaces[spaceId]?.thread?.[threadId])
  const { running, run } = useNoticeActions({ spaceId, threadId })
  const client = useMemo(() => {
    const notices = offered(pushedNotices(held), running)
    return {
      threadNotices: () => notices,
      onThreadNotices: () => () => undefined,
      slotAction: run,
    }
  }, [held, running, run])
  return <ThreadNoticesProvider client={client}>{children}</ThreadNoticesProvider>
}
