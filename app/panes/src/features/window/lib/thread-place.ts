import { useMemo } from 'react'
import { useStore } from 'zustand'
import { entityOf, entityStore } from '@/core/entities/entity/entity-store'
import { extensionStore } from '@/core/entities/extension/extension-store'
import { spaceOfKey } from '@/core/entities/operation/list/space-of-key'
import type { SpaceDecorations } from '@/core/entities/extension/space-decorations'
import { splitHostKey } from '@/core/stream/scope/host-scope'
import type { ChatHeaderModel } from '@/features/tabs/hooks/chat-header-model'
import { useResolvedHost } from '@/lib/host/host-resolve'

type Decoration = NonNullable<SpaceDecorations['thread']>[string][number]

interface Segment {
  text: string
  tone: string
  mono: boolean
}

const SUBTITLE_SURFACE = 'row.subtitle'

export function useThreadPlace(threadId: string): { hostId: string; spaceId: string } {
  const spaceId = useStore(entityStore, () => spaceOfKey(threadId) ?? '')
  const hostId = useResolvedHost({ projectId: spaceId }) ?? ''
  return { hostId, spaceId }
}

export function useFolderGone(threadId: string): boolean {
  const { hostId } = useThreadPlace(threadId)
  return useStore(entityStore, (s) => {
    const folderId = entityOf(s, 'thread', hostId, threadId)?.folderId
    return !!folderId && !!entityOf(s, 'folder', hostId, folderId)?.detached
  })
}

function segmentsOf(decorations: readonly Decoration[]): Segment[] {
  return decorations.flatMap(({ surface, kind, data }) => {
    if (surface !== SUBTITLE_SURFACE || kind !== 'subtitle') return []
    return (data as { segments?: Segment[] } | undefined)?.segments ?? []
  })
}

function subtitleOf(segments: readonly Segment[]): ChatHeaderModel['branch'] {
  const textOf = (tone: string) => segments.find((s) => s.mono && s.tone === tone)?.text
  const name = textOf('muted')
  if (!name) return undefined
  const added = textOf('positive')
  const deleted = textOf('negative')
  return { name, ...(added && { added }), ...(deleted && { deleted }) }
}

export function useThreadSubtitle(threadId: string): ChatHeaderModel['branch'] {
  const { hostId, spaceId } = useThreadPlace(threadId)
  const folderId = useStore(entityStore, (s) => {
    const owned = Object.entries(s.byKind.folder).find(
      ([key, { data }]) => data.forThread === threadId && splitHostKey(key).hostId === hostId,
    )
    return owned?.[1].data.id
  })
  const own = useStore(extensionStore, (s) => s.hosts[hostId]?.spaces[spaceId]?.thread?.[threadId])
  const folder = useStore(extensionStore, (s) =>
    folderId ? s.hosts[hostId]?.spaces[spaceId]?.folder?.[folderId] : undefined,
  )
  const gone = useFolderGone(threadId)
  return useMemo(
    () => (gone ? undefined : subtitleOf(segmentsOf([...(folder ?? []), ...(own ?? [])]))),
    [gone, folder, own],
  )
}
