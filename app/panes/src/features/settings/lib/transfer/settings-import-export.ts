import {
  defaultSettings,
  getDefaultSettingsSnapshot,
} from '@/features/settings/config/default-settings'
import { normalizeSettings } from '@/features/settings/lib/storage/settings-normalization'
import type { SettingsExportPayload } from '@/features/settings/lib/transfer/settings-export-payload'
import type { Settings } from '@/features/settings/types/state/settings'

const SETTINGS_EXPORT_FORMAT = 'crowbar.settings'
const SETTINGS_EXPORT_VERSION = 1

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
}

function cloneSettings(settings: Settings): Settings {
  return structuredClone(settings)
}

function pickSettings(value: unknown): Partial<Settings> | null {
  if (!isRecord(value)) return null
  const keys = (Object.keys(defaultSettings) as Array<keyof Settings>).filter((key) => key in value)
  return Object.fromEntries(keys.map((key) => [key, value[key]])) as Partial<Settings>
}

function getSettingsCandidate(value: unknown): unknown {
  const isExportEnvelope =
    isRecord(value) &&
    value.format === SETTINGS_EXPORT_FORMAT &&
    value.version === SETTINGS_EXPORT_VERSION
  return isExportEnvelope ? value.settings : value
}

export function createSettingsExportPayload(settings: Settings): SettingsExportPayload {
  return {
    format: SETTINGS_EXPORT_FORMAT,
    version: SETTINGS_EXPORT_VERSION,
    exportedAt: new Date().toISOString(),
    settings: cloneSettings(settings),
  }
}

export function parseSettingsImportJson(jsonString: string): Settings | null {
  const parsed = JSON.parse(jsonString)
  const importedSettings = pickSettings(getSettingsCandidate(parsed))

  if (!importedSettings || Object.keys(importedSettings).length === 0) {
    return null
  }

  return normalizeSettings({
    ...getDefaultSettingsSnapshot(),
    ...importedSettings,
  })
}
