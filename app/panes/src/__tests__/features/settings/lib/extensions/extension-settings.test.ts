import { describe, expect, it } from 'vitest'
import { settingRows } from '@/features/settings/lib/extensions/extension-settings'

const declared = (type: string, fallback: unknown, scope = 'global') => ({
  key: 'git.x',
  section: 'Git View',
  title: 'Compact',
  description: 'Denser',
  type,
  default: fallback,
  scope,
})

const shown = (setting: ReturnType<typeof declared>, raw: string | null, space?: string) => {
  const values = raw === null ? [] : [{ key: 'git.x', space, value: raw }]
  return settingRows([setting], values, 's1')[0]!
}

describe('settingRows', () => {
  it.each([
    ['boolean', false, null, false, false],
    ['boolean', false, 'true', true, true],
    ['boolean', false, '{', false, false],
    ['number', 4, '8', 8, true],
    ['number', 4, 'eight', 4, false],
    ['string', 'main', 'dev', 'dev', true],
    ['string', 'main', '123', '123', true],
    ['string', 'main', 'true', 'true', true],
    ['path', '/a', '/b c', '/b c', true],
  ])('reads a %s defaulting to %s from %j', (type, fallback, raw, value, changed) => {
    expect(shown(declared(type, fallback), raw)).toMatchObject({ value, changed })
  })

  it('gives the default after a reset', () => {
    const values = [{ key: 'git.x', value: '', reset: true }]

    expect(settingRows([declared('string', 'main')], values)[0]).toMatchObject({
      value: 'main',
      changed: false,
    })
  })

  it.each([
    ['the shown Space’s value', 's1', true],
    ['not another Space’s', 's2', false],
  ])('gives a per-Space setting %s', (_, space, value) => {
    const row = shown(declared('boolean', false, 'space'), 'true', space)

    expect(row).toMatchObject({ value, space: 's1' })
  })
})
