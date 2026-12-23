import type { ExtensionsRead } from '@/features/settings/lib/extensions/extensions-read'
import type {
  ExtensionSettingValue,
  NativeExtensionsSettings,
} from '@/features/window/native-chrome/screen/settings/native-extensions-settings'

type Row = NativeExtensionsSettings['extensions'][number]['settings'][number]
type Declared = ExtensionsRead['declared'][string][number]
type Stored = ExtensionsRead['values'][number]

const PER_SPACE = 'space'

function isValue(value: unknown): value is ExtensionSettingValue {
  return ['string', 'number', 'boolean'].includes(typeof value)
}

function parsed(raw: string): unknown {
  try {
    return JSON.parse(raw) as unknown
  } catch {
    return undefined
  }
}

function settingRow(declared: Declared, values: Stored[], spaceId?: string): Row {
  const { key, section, title, description, type, scope } = declared
  const space = scope === PER_SPACE ? spaceId : undefined
  const fallback = isValue(declared.default) ? declared.default : ''
  const held = values.find((value) => value.key === key && value.space === space)
  const stored = held && !held.reset ? parsed(held.value) : undefined
  const value = isValue(stored) ? stored : fallback
  const changed = value !== fallback
  return { key, space, section, title, description, type, value, changed }
}

export function settingRows(declared: Declared[], values: Stored[], spaceId?: string): Row[] {
  return declared.map((setting) => settingRow(setting, values, spaceId))
}
