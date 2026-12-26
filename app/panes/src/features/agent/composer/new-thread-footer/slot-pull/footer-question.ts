import type { DraftTarget } from '@/entries/document/draft-target'
import { isDraftChatId } from '@/features/agent/lib/chat/draft-chat'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { resolvedHostOf } from '@/lib/host/host-resolve'

export interface FooterQuestion extends Pick<DraftTarget, 'spaceId' | 'folderId' | 'mode'> {
  draftId: string
  hostId: string
}

export function shownQuestion(): FooterQuestion | null {
  const { panes, activePaneId } = windowPaneStore.getState()
  const pane = panes[activePaneId]
  if (!pane?.draft?.spaceId || !isDraftChatId(pane.chatId)) return null
  const { spaceId, folderId, mode } = pane.draft
  const hostId = resolvedHostOf({ projectId: spaceId })
  if (hostId === null) return null
  return { draftId: pane.chatId ?? '', hostId, spaceId, folderId, mode }
}

export function questionKey(question: FooterQuestion | null): string {
  if (!question) return ''
  const { draftId, hostId, spaceId, folderId, mode } = question
  return JSON.stringify([draftId, hostId, spaceId, folderId, mode])
}

export function footerPath({ spaceId, folderId, mode }: FooterQuestion): string {
  const space = encodeURIComponent(spaceId)
  const folder = encodeURIComponent(folderId)
  return `/v1/slots/new-thread.footer?space=${space}&folder=${folder}&mode=${mode}`
}
