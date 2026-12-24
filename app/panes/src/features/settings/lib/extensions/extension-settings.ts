import type { ExtensionsRead } from '@/features/settings/lib/extensions/extensions-read'
import type { NativeExtensionsSettings } from '@/features/window/native-chrome/screen/settings/native-extensions-settings'

type Row = NativeExtensionsSettings['extensions'][number]['settings'][number]
type Declared = NonNullable<ExtensionsRead['records'][number]['settings']>[number]
type Stored = ExtensionsRead['values'][number]

const PER_SPACE = 'space'
const TEXTS: readonly string[] = ['string', 'path']

function isValue(value: unknown): value is Row['value'] {
  return ['string', 'number', 'boolean'].includes(typeof value)
}

function read(type: string, raw: string): unknown {
  if (TEXTS.includes(type)) return raw
  try {
    const value = JSON.parse(raw) as unknown
    return typeof value === type ? value : undefined
  } catch {
    return undefined
  }
}

function settingRow(declared: Declared, values: Stored[], spaceId?: string): Row {
  const { key, section, title, description, type, scope } = declared
  const space = scope === PER_SPACE ? spaceId : undefined
  const fallback = isValue(declared.default) ? declared.default : ''
  const held = values.find((value) => value.key === key && value.space === space)
  const stored = held && !held.reset ? read(type, held.value) : undefined
  const value = isValue(stored) ? stored : fallback
  const changed = value !== fallback
  return { key, space, section, title, description, type, value, changed }
}

export function settingRows(declared: Declared[], values: Stored[], spaceId?: string): Row[] {
  return declared.map((setting) => settingRow(setting, values, spaceId))
}
