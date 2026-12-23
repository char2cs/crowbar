const DECORATION_KINDS = ['subtitle', 'badge', 'chip', 'notice', 'actions'] as const
const TARGET_KINDS = ['folder', 'thread', 'space', 'file', 'panel'] as const

type TargetKind = (typeof TARGET_KINDS)[number]

interface Decoration {
  owner: string
  surface: string
  kind: (typeof DECORATION_KINDS)[number]
  data: unknown
}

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

export type SpaceDecorations = Readonly<
  Partial<Record<TargetKind, Readonly<Record<string, Decoration[]>>>>
>

function isOneOf<T extends string>(known: readonly T[], kind: string): kind is T {
  return (known as readonly string[]).includes(kind)
}

export function decorationsByTarget({ entries }: DecorationSnapshot): SpaceDecorations {
  const byTarget: Partial<Record<TargetKind, Record<string, Decoration[]>>> = {}
  for (const { owner, targetKind, targetId, surface, items } of entries) {
    if (!isOneOf(TARGET_KINDS, targetKind)) continue
    for (const { kind, data } of items ?? []) {
      if (!isOneOf(DECORATION_KINDS, kind)) continue
      const byId = (byTarget[targetKind] ??= {})
      ;(byId[targetId] ??= []).push({ owner, surface, kind, data })
    }
  }
  return byTarget
}

const mapValues = <T>(record: object, map: (value: T) => T) =>
  Object.fromEntries(Object.entries(record).map(([key, value]) => [key, map(value as T)]))

export function inOwnerOrder(
  decorations: SpaceDecorations,
  owners: readonly string[],
): SpaceDecorations {
  const places = new Map(owners.map((owner, at) => [owner, at]))
  const placeOf = ({ owner }: Decoration) => places.get(owner) ?? places.size
  const sorted = (held: Decoration[]) => [...held].sort((a, b) => placeOf(a) - placeOf(b))
  return mapValues(decorations, (byId: Record<string, Decoration[]>) => mapValues(byId, sorted))
}
