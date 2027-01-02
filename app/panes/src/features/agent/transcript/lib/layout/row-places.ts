import type { TranscriptItem } from '@/features/agent/stores/item/transcript-item'
import type { UserItem } from '@/features/agent/stores/item/dialogue/user-item'
import { isNotice } from '@/features/agent/transcript/rows/notice/marker-notice-words'
import type { RowPlace } from '@/features/agent/transcript/rows/row-place'

type ItemOf = (id: string) => TranscriptItem | undefined

interface PlaceQuery {
  ids: string[]
  itemOf: ItemOf
  working: boolean
  fromStart: boolean
}

export const compact = (id: string, item: TranscriptItem | undefined) =>
  id.startsWith('g:') ||
  item?.kind === 'tool' ||
  item?.kind === 'ask' ||
  (item?.kind === 'marker' && !isNotice(item))

export const samePlace = (a: RowPlace | undefined, b: RowPlace) =>
  !!a && a.firstTurn === b.firstTurn && a.firstReply === b.firstReply && a.turnbar === b.turnbar

const isQuiet = (item: TranscriptItem) =>
  item.kind === 'user' && (item.origin === 'harness' || item.origin === 'note')

const isUser = (item: TranscriptItem | undefined): item is UserItem => item?.kind === 'user'

const KEEPS_RUN: string[] = ['user', 'text', 'marker']

class PlaceRun {
  readonly places = new Map<string, RowPlace>()
  private lastText: string | undefined
  private firstReply: string | undefined

  constructor(private readonly firstTurn: string | undefined) {}

  user(id: string): void {
    this.handBack()
    this.places.set(id, { firstTurn: id === this.firstTurn })
  }

  text(id: string, messageId: string): void {
    if (this.firstTurn && !this.firstReply) this.firstReply = messageId
    this.lastText = id
    this.places.set(id, { firstReply: messageId === this.firstReply, turnbar: false })
  }

  interrupt(): void {
    this.lastText = undefined
  }

  handBack(): void {
    const place = this.lastText ? this.places.get(this.lastText) : undefined
    if (place) place.turnbar = true
    this.lastText = undefined
  }
}

function take(run: PlaceRun, id: string, item: TranscriptItem | undefined): void {
  if (item?.kind === 'text') run.text(id, item.id)
  if (isUser(item) && !isQuiet(item)) run.user(id)
  if (!item || !KEEPS_RUN.includes(item.kind)) run.interrupt()
}

export function placesOf({ ids, itemOf, working, fromStart }: PlaceQuery): Map<string, RowPlace> {
  const first = fromStart ? itemOf(ids[0] ?? '') : undefined
  const run = new PlaceRun(isUser(first) ? first.id : undefined)
  for (const id of ids) take(run, id, itemOf(id))
  run[working ? 'interrupt' : 'handBack']()
  return run.places
}
