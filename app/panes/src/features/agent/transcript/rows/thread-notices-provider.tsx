import { createContext, useContext, useMemo, useSyncExternalStore, type ReactNode } from 'react'
import type { PaneClient } from '@/sdk/pane/pane-client'
import type { SlotNotice } from '@/sdk/slot/footer/slot-notice'

type NoticeClient = Pick<PaneClient, 'threadNotices' | 'onThreadNotices' | 'slotAction'>

interface ThreadNotices {
  notices: SlotNotice[]
  onAction: (notice: SlotNotice) => void
}

const NO_NOTICES: ThreadNotices = { notices: [], onAction: () => undefined }

const ThreadNoticesContext = createContext<ThreadNotices>(NO_NOTICES)

const actionOf = (client: NoticeClient) => (notice: SlotNotice) => {
  if (notice.action) client.slotAction(notice.extensionId, notice.action, notice.params)
}

export function ThreadNoticesProvider({
  client,
  children,
}: {
  client: NoticeClient
  children: ReactNode
}) {
  const notices = useSyncExternalStore(
    (onChange) => client.onThreadNotices(onChange),
    () => client.threadNotices(),
  )
  const value = useMemo(() => ({ notices, onAction: actionOf(client) }), [notices, client])
  return <ThreadNoticesContext value={value}>{children}</ThreadNoticesContext>
}

export function useThreadNotices(): ThreadNotices {
  return useContext(ThreadNoticesContext)
}
