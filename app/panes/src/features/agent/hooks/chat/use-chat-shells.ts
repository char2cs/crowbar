import { useShallow } from 'zustand/react/shallow'
import { useChatStore } from '@/features/agent/stores/chat-store'
import { shellsOf } from '@/features/agent/stores/fold/ledger/fold-shells'
import type { ShellItem } from '@/features/agent/stores/item/work/shell-item'

const NONE: ShellItem[] = []

export function useChatShells(chatId: string): ShellItem[] {
  return useChatStore(
    useShallow((s) => {
      const feed = s.feeds[chatId]
      return feed ? shellsOf(feed) : NONE
    }),
  )
}
