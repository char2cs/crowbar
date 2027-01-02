import { getAllLanguages, getLanguageIdFromPath } from '@/features/editor/lib/grammar/language-id'
import type { TextItem } from '@/features/agent/stores/item/dialogue/text-item'
import type { MessagePart } from '@/features/agent/transcript/lib/message/message-part'
import type { BlockCut } from '@/features/agent/transcript/lib/message/cuts/block-cut'
import { listCuts } from '@/features/agent/transcript/lib/message/cuts/list-cuts'
import { quoteCuts } from '@/features/agent/transcript/lib/message/cuts/quote-cuts'
import { tableCuts } from '@/features/agent/transcript/lib/message/cuts/table-cuts'
import { paragraphCuts } from '@/features/agent/transcript/lib/message/cuts/paragraph-cuts'
import { cutPlaces } from '@/features/agent/transcript/plate/stream/streaming-markdown-parse'

const FIRST_LENGTH = 64 * 1024
const PART_LENGTH = 8 * 1024

type Place = NonNullable<ReturnType<typeof cutPlaces>>[number]
type Fence = NonNullable<Place['fence']>

type Cut = Place & Partial<BlockCut> & { inBlock?: true }

const markOf = ({ char, length }: Fence) => char.repeat(length)

function isCode({ info }: Fence): boolean {
  const lang = info.trim()
  if (!lang) return true
  return !!getLanguageIdFromPath(`a.${lang}`) || getAllLanguages().some(({ id }) => id === lang)
}

function cutsInBlock(block: string): BlockCut[] {
  if (block.length <= PART_LENGTH) return []
  const inText = paragraphCuts(block).map((at) => ({ at }))
  return [...inText, ...listCuts(block), ...tableCuts(block), ...quoteCuts(block)]
}

function cutsBetween(text: string, start: number, end: number | undefined): Cut[] {
  return cutsInBlock(text.slice(start, end)).map(({ at, opening, resume = at }) => ({
    at: start + at,
    resume: start + resume,
    opening,
    inBlock: true,
  }))
}

function placesIn(text: string): Cut[] {
  const places = cutPlaces(`${text}\n`)
  if (!places) return []
  const starts = [0, ...places.flatMap(({ at, fence }) => (fence ? [] : [at]))]
  const inner = starts.flatMap((start, order) => cutsBetween(text, start, starts[order + 1]))
  return [...places, ...inner].sort((a, b) => a.at - b.at)
}

function cutsOf(text: string): Cut[] {
  let next = FIRST_LENGTH
  return placesIn(text).filter(({ at, fence }) => {
    if (at < next) return false
    if (fence && !isCode(fence)) return false
    next = at + PART_LENGTH
    return true
  })
}

const isInBlock = (cut: Cut | undefined) => !!cut?.fence || !!cut?.inBlock

function seamOf(from: Cut, to: Cut | undefined): MessagePart['seam'] {
  const above = isInBlock(from)
  const below = isInBlock(to)
  if (above && below) return 'both'
  if (above) return 'above'
  return below ? 'below' : undefined
}

function textBetween(text: string, from: Cut, to: Cut | undefined): string {
  const fence = from.fence ? `${markOf(from.fence)}${from.fence.info}\n` : ''
  const opening = from.opening ?? fence
  const closing = to?.fence ? markOf(to.fence) : ''
  return `${opening}${text.slice(from.resume ?? from.at, to?.at)}${closing}`
}

export function messageParts(item: TextItem): MessagePart[] {
  const { text: whole, settled, id } = item
  if (!settled || whole.length <= FIRST_LENGTH) return []
  const cuts = cutsOf(whole)
  if (cuts.length === 0) return []
  return [{ at: 0 }, ...cuts].map((from: Cut, at) => {
    const to = cuts[at]
    const text = textBetween(whole, from, to)
    const seam = seamOf(from, to)
    return { id: at ? `${id}#${at}` : id, text, last: !to, seam, item: { ...item, text } }
  })
}
