export interface PlacementRecord {
  key: string
  hostId: string
  kind: 'thread' | 'space'
  id: string
  spaceId?: string
}
