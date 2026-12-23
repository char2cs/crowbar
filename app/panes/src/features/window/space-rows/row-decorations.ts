import type { RowBadge, RowMark, RowSegment, RowTone } from '@/components/sidebar/sidebar-row'
import type { Folder } from '@/core/entities/wire/folder'
import type { RowDecorations } from '@/features/window/space-rows/extension-row-actions'

const TONES: readonly RowTone[] = [
  'neutral',
  'muted',
  'positive',
  'negative',
  'warning',
  'accent',
]

const IMAGE_PREFIX = 'image:'

const ICON_NAME = /^[A-Za-z0-9_-]+$/

type Fields = Partial<Record<'icon' | 'text' | 'tooltip' | 'tone' | 'mono' | 'lead', unknown>>

const isObject = (value: unknown): value is object => typeof value === 'object' && value !== null

const isTone = (value: unknown): value is RowTone => (TONES as readonly unknown[]).includes(value)

const textOf = (value: unknown) => (typeof value === 'string' ? value : undefined)

function dataOn(decorations: RowDecorations, kind: 'subtitle' | 'badge'): object[] {
  const surface = kind === 'badge' ? 'row.badges' : 'row.subtitle'
  return decorations
    .filter((held) => held.surface === surface && held.kind === kind)
    .map((held) => held.data)
    .filter(isObject)
}

function segmentOf(value: unknown): RowSegment[] {
  if (!isObject(value)) return []
  const { text, tone, mono } = value as Fields
  if (typeof text !== 'string' || !isTone(tone)) return []
  return [{ text, tone, mono: mono === true }]
}

export function rowSubtitle(decorations: RowDecorations): RowSegment[] {
  const [first] = dataOn(decorations, 'subtitle') as { segments?: unknown }[]
  return Array.isArray(first?.segments) ? first.segments.flatMap(segmentOf) : []
}

function badgeOf(data: object): RowBadge[] {
  const { icon, text, tooltip, tone, lead } = data as Fields
  if (!isTone(tone)) return []
  const shown = { icon: textOf(icon), text: textOf(text), tooltip: textOf(tooltip) }
  return [{ ...shown, tone, lead: lead === true }]
}

export function rowBadges(decorations: RowDecorations): RowBadge[] {
  return dataOn(decorations, 'badge').flatMap(badgeOf)
}

export function folderMark({ id, spaceId, style }: Folder): RowMark | undefined {
  const icon = style.icon ?? ''
  if (!icon) return undefined
  if (icon.startsWith(IMAGE_PREFIX)) {
    const folder = `/v1/spaces/${encodeURIComponent(spaceId)}/folders/${encodeURIComponent(id)}`
    return { kind: 'image', value: `${folder}/icon?v=${icon.slice(IMAGE_PREFIX.length)}` }
  }
  return { kind: ICON_NAME.test(icon) ? 'icon' : 'emoji', value: icon }
}
