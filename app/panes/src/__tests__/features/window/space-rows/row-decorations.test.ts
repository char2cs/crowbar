import { describe, expect, it } from 'vitest'
import { folderMark, rowBadges, rowSubtitle } from '@/features/window/space-rows/row-decorations'
import { folderRecord } from '@/__tests__/__fixtures__/entities/space-entities'

const held = (surface: string, kind: 'subtitle' | 'badge', data: unknown) => ({
  owner: 'git',
  surface,
  kind,
  data,
})

const line = (...segments: unknown[]) => held('row.subtitle', 'subtitle', { segments, priority: 0 })

const segment = { text: 'main', tone: 'muted', mono: true }

describe('rowSubtitle', () => {
  it.each([
    ['the first pushed line', [line(segment), line({ ...segment, text: 'other' })], [segment]],
    ['only segments it can tone', [line({ ...segment, tone: 'loud' }, segment)], [segment]],
    ['nothing from another surface', [held('row.badges', 'subtitle', {})], []],
    ['nothing from data that is no line', [held('row.subtitle', 'subtitle', 'x')], []],
  ])('reads %s', (_, decorations, expected) => {
    expect(rowSubtitle(decorations)).toEqual(expected)
  })
})

describe('rowBadges', () => {
  it.each([
    [
      'every pushed badge',
      [
        held('row.badges', 'badge', { icon: 'lock', tone: 'neutral', lead: true }),
        held('row.badges', 'badge', { text: 'M', tone: 'warning', tooltip: 'modified' }),
      ],
      [
        { icon: 'lock', tone: 'neutral', lead: true },
        { text: 'M', tone: 'warning', tooltip: 'modified', lead: false },
      ],
    ],
    ['no badge of an unknown tone', [held('row.badges', 'badge', { tone: 'loud' })], []],
  ])('reads %s', (_, decorations, expected) => {
    expect(rowBadges(decorations)).toEqual(expected)
  })
})

describe('folderMark', () => {
  it.each([
    ['', undefined],
    ['lock-fill', { kind: 'icon', value: 'lock-fill' }],
    ['🚀', { kind: 'emoji', value: '🚀' }],
    ['image:abc', { kind: 'image', value: '/v1/spaces/s1/folders/w/icon?v=abc' }],
  ])('draws the style icon "%s"', (icon, mark) => {
    expect(folderMark(folderRecord({ id: 'w', style: { icon } }))).toEqual(mark)
  })
})
