import { entityStore, type EntityState } from '@/core/entities/entity/entity-store'
import { splitHostKey } from '@/core/stream/scope/host-scope'
import { isHostSynced } from '@/core/entities/selection/host-synced'
import { LOCAL_HOST } from '@/features/hosts/types/local-host'
import type { ChatEntity } from '@/core/entities/chat/chat-entity'
import { clearScrollPosition } from '@/features/agent/hooks/transcript/transcript-scroll-positions'
import { chatPaneIndex } from '@/features/panes/lib/view/view-selectors'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'

type Chats = EntityState['byKind']['chat']

const forgetters = new Set<(chatId: string) => void>()

export function forgetWithChat(forget: (chatId: string) => void): void {
  forgetters.add(forget)
}

function forget(chatId: string) {
  for (const drop of forgetters) drop(chatId)
  clearScrollPosition(chatId)
  windowPaneStore.getState().paneActions.forgetChat(chatId)
}

function releaseRunner(runnerId: string, chatId: string) {
  const { panes, paneActions } = windowPaneStore.getState()
  const holders = Object.values(panes).filter(
    (pane) => pane.runnerId === runnerId && pane.chatId === chatId,
  )
  for (const pane of holders) paneActions.setPaneRunner(pane.id, null)
}

function adoptIfViewless(chat: ChatEntity) {
  const { panes, paneActions } = windowPaneStore.getState()
  if (chatPaneIndex(panes).has(chat.id) || !chat.projectId) return
  paneActions.adoptBackgroundChat(chat.id, chat.projectId, chat.workspaceId)
}

function leaveAlone() {}

function replacedRunnerId(was: ChatEntity | undefined, data: ChatEntity) {
  const previous = was?.liveRunnerId
  return previous && previous !== data.liveRunnerId ? previous : null
}

function startedWorking(was: ChatEntity | undefined, data: ChatEntity) {
  return data.working && !was?.working
}

function followChange(
  was: ChatEntity | undefined,
  data: ChatEntity,
  adopt: (chat: ChatEntity) => void,
) {
  const replaced = replacedRunnerId(was, data)
  if (replaced) releaseRunner(replaced, data.id)
  if (startedWorking(was, data)) adopt(data)
}

function followChats(next: Chats, prev: Chats, adopt: (chat: ChatEntity) => void) {
  for (const key of Object.keys(prev)) if (!(key in next)) forget(splitHostKey(key).id)
  for (const [key, { data }] of Object.entries(next)) {
    const was = prev[key]?.data
    if (was !== data) followChange(was, data, adopt)
  }
}

export function followChatLifecycle(): () => void {
  return entityStore.subscribe((s, prev) => {
    if (s.byKind.chat === prev.byKind.chat) return
    const adopt = isHostSynced(prev, LOCAL_HOST.id) ? adoptIfViewless : leaveAlone
    followChats(s.byKind.chat, prev.byKind.chat, adopt)
  })
}
