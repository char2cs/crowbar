import type { SpaceDecorations } from '@/core/entities/extension/space-decorations'

const DECORATION_KINDS = ['subtitle', 'badge', 'chip', 'notice', 'actions'] as const
const TARGET_KINDS = ['folder', 'thread', 'space', 'file', 'panel'] as const

type TargetKind = (typeof TARGET_KINDS)[number]

export interface DecorationSnapshot {
  revision: number
  entries: {
    owner: string
    targetKind: string
    targetId: string
    surface: string
    items: { kind: string; data?: unknown }[] | null
  }[]
}

type Entry = DecorationSnapshot['entries'][number]
type Draft = Partial<Record<TargetKind, Record<string, Drawn['decoration'][]>>>
type Drawn = ReturnType<typeof drawn>[number]

function isOneOf<T extends string>(known: readonly T[], kind: string): kind is T {
  return (known as readonly string[]).includes(kind)
}

function drawn({ owner, targetKind, targetId, surface, items }: Entry) {
  if (!isOneOf(TARGET_KINDS, targetKind)) return []
  return (items ?? []).flatMap(({ kind, data }) => {
    if (!isOneOf(DECORATION_KINDS, kind)) return []
    return [{ targetKind, targetId, decoration: { owner, surface, kind, data } }]
  })
}

function file(draft: Draft, { targetKind, targetId, decoration }: Drawn): Draft {
  const byId = (draft[targetKind] ??= Object.create(null) as NonNullable<Draft[TargetKind]>)
  ;(byId[targetId] ??= []).push(decoration)
  return draft
}

export function decorationsByTarget({ entries }: DecorationSnapshot): SpaceDecorations {
  return entries.flatMap(drawn).reduce(file, {})
}
