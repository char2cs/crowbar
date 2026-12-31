import { entityStore } from '@/core/entities/entity/entity-store'
import type { EntityState } from '@/core/entities/entity/entity-state'
import type { StoredKind } from '@/core/entities/entity/stored-kind'
import { isHostSynced } from '@/core/entities/sidebar/host-synced'
import { splitHostKey } from '@/core/stream/scope/host-scope'
import { forgetDraftFilesUnless } from '@/features/agent/composer/draft/persist/draft-file'
import { isDraftChatId, placesOfDraft } from '@/features/agent/lib/chat/draft-chat'
import { reportBackground } from '@/lib/errors/report'
import { hostSources } from '@/lib/host/host-sources'
import { isPhone } from '@/lib/shell/platform'
import { LOCAL_HOST_ID } from '@/lib/ws/daemon/local-host-id'

function isEveryHostRead(s: EntityState): boolean {
  const sources = hostSources()
  const local = !isPhone() && sources.hasLocalDaemon() ? [LOCAL_HOST_ID] : []
  const hosts = [...local, ...sources.hostIds()]
  return hosts.length > 0 && hosts.every((hostId) => isHostSynced(s, hostId))
}

function idsOf(s: EntityState, ...kinds: StoredKind[]): Set<string> {
  const keys = kinds.flatMap((kind) => Object.keys(s.byKind[kind]))
  return new Set(keys.map((key) => splitHostKey(key).id))
}

function sweep(s: EntityState): Promise<void> {
  const spaces = idsOf(s, 'space')
  const folders = idsOf(s, 'folder').add('')
  const threads = idsOf(s, 'thread', 'chat')
  const parents = new Set(threads).add('')
  return forgetDraftFilesUnless((id) => {
    if (!isDraftChatId(id)) return threads.has(id)
    const places = placesOfDraft(id)
    if (!places) return true
    return spaces.has(places.space) && folders.has(places.folder) && parents.has(places.thread)
  })
}

export function sweepDraftFiles(): void {
  const stop = entityStore.subscribe((s) => {
    if (!isEveryHostRead(s)) return
    stop()
    sweep(s).catch((err: unknown) =>
      reportBackground(err, { action: 'Could not delete the files of drafts that are gone' }),
    )
  })
}
