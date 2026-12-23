import { entityStore, type EntityState } from '@/core/entities/entity/entity-store'
import { splitHostKey } from '@/core/stream/scope/host-scope'
import { isHostSynced } from '@/core/entities/sidebar/host-synced'
import { LOCAL_HOST } from '@/features/hosts/types/local-host'
import { chatViewOf } from '@/core/entities/sidebar/views-from-entities'
import type { AgentChat } from '@/core/entities/wire/chat/agent-chat'
import { chatPaneIndex } from '@/features/panes/lib/view/view-selectors'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'

type Forget = (chatId: string) => void

function createForgetters() {
  const forgetters = new Set<Forget>()
  function add(forget: Forget): void {
    forgetters.add(forget)
  }
  function run(chatId: string): void {
    for (const drop of forgetters) drop(chatId)
  }
  return { add, run }
}

const forgetters = createForgetters()

export const forgetWithChat = forgetters.add

function forget(chatId: string) {
  forgetters.run(chatId)
  windowPaneStore.getState().paneActions.forgetChat(chatId)
}

function releaseRunner(runnerId: string, chatId: string) {
  const { panes, paneActions } = windowPaneStore.getState()
  const holders = Object.values(panes).filter(
    (pane) => pane.runnerId === runnerId && pane.chatId === chatId,
  )
  for (const pane of holders) paneActions.setPaneRunner(pane.id, null)
}

function adoptIfViewless(chat: AgentChat, spaceId: string) {
  const { panes, paneActions } = windowPaneStore.getState()
  if (chatPaneIndex(panes).has(chat.id) || !spaceId) return
  paneActions.adoptBackgroundChat(chat.id, spaceId, chat.workspaceId)
}

function leaveAlone() {}

type Adopt = typeof adoptIfViewless

function viewAt(s: EntityState, key: string): AgentChat | undefined {
  const thread = s.byKind.thread[key]?.data
  const chat = s.byKind.chat[key]?.data
  if (!thread && !chat) return undefined
  return chatViewOf({ id: splitHostKey(key).id, thread, chat })
}

function isDeleted(s: EntityState, prev: EntityState, key: string): boolean {
  if (s.byKind.thread[key]) return false
  return key in prev.byKind.thread || !s.byKind.chat[key]
}

function followChange(s: EntityState, prev: EntityState, key: string, adopt: Adopt) {
  const was = viewAt(prev, key)
  const now = viewAt(s, key)
  if (!now) return
  if (was?.liveRunnerId && was.liveRunnerId !== now.liveRunnerId) {
    releaseRunner(was.liveRunnerId, now.id)
  }
  const spaceId = s.byKind.thread[key]?.data.spaceId ?? s.byKind.chat[key]?.data.spaceId
  if (now.working && !was?.working) adopt(now, spaceId ?? '')
}

function changedKeys(s: EntityState, prev: EntityState): Set<string> {
  const changed = (['thread', 'chat'] as const).flatMap((kind) =>
    changedIn(s.byKind[kind], prev.byKind[kind]),
  )
  return new Set(changed)
}

function changedIn(next: Record<string, unknown>, held: Record<string, unknown>): string[] {
  if (next === held) return []
  const keys = new Set([...Object.keys(held), ...Object.keys(next)])
  return [...keys].filter((key) => next[key] !== held[key])
}

function applyChange(s: EntityState, prev: EntityState, key: string, adopt: Adopt) {
  if (isDeleted(s, prev, key)) return forget(splitHostKey(key).id)
  followChange(s, prev, key, adopt)
}

export function followChatLifecycle(): () => void {
  return entityStore.subscribe((s, prev) => {
    const adopt = isHostSynced(prev, LOCAL_HOST.id) ? adoptIfViewless : leaveAlone
    for (const key of changedKeys(s, prev)) applyChange(s, prev, key, adopt)
  })
}
