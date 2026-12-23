import type { SidebarRow } from '@/components/sidebar/sidebar-row'
import type { Folder } from '@/core/entities/wire/folder'
import type { RowFacts } from '@/features/window/space-rows/row-facts'

type RowSegment = NonNullable<SidebarRow['subtitle']>[number]
type RowBadge = NonNullable<SidebarRow['badges']>[number]
type RowTone = RowSegment['tone']

type Decorations = RowFacts['decorations']

const BADGE = 'badge'
const SUBTITLE = 'subtitle'

const TONES: readonly RowTone[] = ['neutral', 'muted', 'positive', 'negative', 'warning', 'accent']

const IMAGE_PREFIX = 'image:'

const ICON_NAME = /^[A-Za-z0-9_-]+$/

type Fields = Partial<Record<'icon' | 'text' | 'tooltip' | 'tone' | 'mono' | 'lead', unknown>>

const isObject = (value: unknown): value is object => typeof value === 'object' && value !== null

const isTone = (value: unknown): value is RowTone => (TONES as readonly unknown[]).includes(value)

const textOf = (value: unknown) => (typeof value === 'string' ? value : undefined)

function dataOn(decorations: Decorations, kind: typeof SUBTITLE | typeof BADGE): object[] {
  const surface = kind === BADGE ? 'row.badges' : 'row.subtitle'
  return decorations.flatMap((held) => {
    const wanted = held.surface === surface && held.kind === kind
    return wanted && isObject(held.data) ? [held.data] : []
  })
}

function segmentOf(value: unknown): RowSegment[] {
  if (!isObject(value)) return []
  const { text, tone, mono } = value as Fields
  if (typeof text !== 'string' || !isTone(tone)) return []
  return [{ text, tone, mono: mono === true }]
}

export function rowSubtitle(decorations: Decorations): RowSegment[] {
  const [first] = dataOn(decorations, SUBTITLE) as { segments?: unknown }[]
  return Array.isArray(first?.segments) ? first.segments.flatMap(segmentOf) : []
}

function badgeOf(data: object): RowBadge[] {
  const { icon, text, tooltip, tone, lead } = data as Fields
  if (!isTone(tone)) return []
  const shown = { icon: textOf(icon), text: textOf(text), tooltip: textOf(tooltip) }
  return [{ ...shown, tone, lead: lead === true }]
}

export function rowBadges(decorations: Decorations): RowBadge[] {
  return dataOn(decorations, BADGE).flatMap(badgeOf)
}

export function folderMark({ id, spaceId, style }: Folder): SidebarRow['mark'] {
  const icon = style.icon ?? ''
  if (!icon) return undefined
  if (icon.startsWith(IMAGE_PREFIX)) {
    const folder = `/v1/spaces/${encodeURIComponent(spaceId)}/folders/${encodeURIComponent(id)}`
    return { kind: 'image', value: `${folder}/icon?v=${icon.slice(IMAGE_PREFIX.length)}` }
  }
  return { kind: ICON_NAME.test(icon) ? 'icon' : 'emoji', value: icon }
}
