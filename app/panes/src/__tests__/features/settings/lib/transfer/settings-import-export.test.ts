import { describe, expect, it } from 'vitest'
import { defaultSettings } from '@/features/settings/config/default-settings'
import {
  createSettingsExportPayload,
  parseSettingsImportJson,
} from '@/features/settings/lib/transfer/settings-import-export'

const EXPORTED_AT = '2026-04-25T00:00:00.000Z'

const rawImport = { fontSize: 17, fileTreeDensity: 'unknown', unknownSetting: true }
const versionedImport = {
  format: 'crowbar.settings',
  version: 1,
  exportedAt: EXPORTED_AT,
  settings: { ...defaultSettings, wordWrap: true },
}

describe('settings import/export', () => {
  it('creates a versioned settings export payload', () => {
    const payload = createSettingsExportPayload({ ...defaultSettings, fontSize: 15 })

    expect(payload).toMatchObject({ format: 'crowbar.settings', version: 1 })
    expect(payload.settings.fontSize).toBe(15)
  })

  it.each([
    [
      'raw settings objects, ignoring unknown keys',
      rawImport,
      { fontSize: 17, fileTreeDensity: 'default' },
    ],
    ['versioned payloads', versionedImport, { wordWrap: true }],
  ])('imports %s', (_name, json, expected) => {
    const imported = parseSettingsImportJson(JSON.stringify(json))

    expect(imported).toMatchObject(expected)
    expect(imported).not.toHaveProperty('unknownSetting')
  })

  it('returns nothing when no known setting is present', () => {
    expect(parseSettingsImportJson('{"unknownSetting":true}')).toBeNull()
  })
})
