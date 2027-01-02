import { getAllLanguages, getLanguageIdFromPath } from '@/features/editor/lib/grammar/language-id'
import type { TextItem } from '@/features/agent/stores/item/dialogue/text-item'
import type { MessagePart } from '@/features/agent/transcript/lib/message/message-part'
import { cutPlaces } from '@/features/agent/transcript/plate/stream/streaming-markdown-parse'

const FIRST_LENGTH = 64 * 1024
const PART_LENGTH = 8 * 1024

type Cut = ReturnType<typeof cutPlaces>[number]
type Fence = NonNullable<Cut['fence']>

const markOf = ({ char, length }: Fence) => char.repeat(length)

function isCode({ info }: Fence): boolean {
  const lang = info.trim()
  if (!lang) return true
  return !!getLanguageIdFromPath(`a.${lang}`) || getAllLanguages().some(({ id }) => id === lang)
}

function cutsOf(text: string): Cut[] {
  const cuts: Cut[] = []
  let next = FIRST_LENGTH
  for (const place of cutPlaces(text)) {
    if (place.at < next || (place.fence && !isCode(place.fence))) continue
    cuts.push(place)
    next = place.at + PART_LENGTH
  }
  return cuts
}

function seamOf(above: Fence | undefined, below: Fence | undefined): MessagePart['seam'] {
  if (above && below) return 'both'
  if (above) return 'above'
  return below && 'below'
}

function textBetween(text: string, from: Cut, to: Cut | undefined): string {
  const opening = from.fence ? `${markOf(from.fence)}${from.fence.info}\n` : ''
  const closing = to?.fence ? markOf(to.fence) : ''
  return `${opening}${text.slice(from.at, to?.at)}${closing}`
}

export function messageParts(item: TextItem): MessagePart[] {
  const { text: whole, settled, id } = item
  if (!settled || whole.length <= FIRST_LENGTH) return []
  const cuts = cutsOf(whole)
  if (cuts.length === 0) return []
  return [{ at: 0 }, ...cuts].map((from: Cut, at) => {
    const to = cuts[at]
    const text = textBetween(whole, from, to)
    const seam = seamOf(from.fence, to?.fence)
    return { id: at ? `${id}#${at}` : id, text, last: !to, seam, item: { ...item, text } }
  })
}
