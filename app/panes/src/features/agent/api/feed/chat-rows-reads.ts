import type { LedgerRow } from '@/features/agent/api/row/ledger-row'
import { PAGE_BYTES } from '@/features/agent/lib/turn/feed-window'
import { apiFetch } from '@/lib/api/fetch'
<<<<<<< HEAD:app/panes/src/features/agent/api/chat-rows-reads.ts
import { chatBaseOn } from '@/lib/workspace/scope/workspace-scope-url'
import type { RowsPage } from '@/features/agent/api/feed/rows-page'
=======
import { chatBaseOn } from '@/lib/workspace/scope/workspace-scope-url'
import type { RowsPage } from '@/features/agent/api/feed/rows-page'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/api/feed/chat-rows-reads.ts

export function readOlderRows(hostId: string, chatId: string, before: number): Promise<RowsPage> {
  return apiFetch<RowsPage>(
    `${chatBaseOn(hostId, chatId)}/rows?before=${before}&bytes=${PAGE_BYTES}`,
  )
}

export function readRow(hostId: string, chatId: string, seq: number): Promise<LedgerRow> {
  return apiFetch<LedgerRow>(`${chatBaseOn(hostId, chatId)}/rows/${seq}`)
}
