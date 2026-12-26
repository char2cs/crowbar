interface Decoration {
  owner: string
  surface: string
  kind: 'subtitle' | 'badge' | 'chip' | 'notice' | 'actions'
  data: unknown
}

type TargetKind = 'folder' | 'thread' | 'space' | 'file' | 'panel'

export type SpaceDecorations = Readonly<
  Partial<Record<TargetKind, Readonly<Record<string, Decoration[]>>>>
>

function mapValues<T>(record: object, map: (value: T) => T): Record<string, T> {
  const mapped = Object.entries(record).map(([key, value]) => [key, map(value as T)])
  return Object.assign(Object.create(null), Object.fromEntries(mapped))
}

export function inOwnerOrder(
  decorations: SpaceDecorations,
  owners: readonly string[],
): SpaceDecorations {
  const places = new Map(owners.map((owner, at) => [owner, at]))
  const placeOf = ({ owner }: Decoration) => places.get(owner) ?? places.size
  const sorted = (held: Decoration[]) => [...held].sort((a, b) => placeOf(a) - placeOf(b))
  return mapValues(decorations, (byId: Record<string, Decoration[]>) => mapValues(byId, sorted))
}
