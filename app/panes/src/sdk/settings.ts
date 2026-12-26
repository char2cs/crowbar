import { page } from './page-api.js'
import type { SettingValues } from './payload/setting-values.js'

export const settings = {
  get(): SettingValues {
    return page().settings()
  },
  set(key: string, value: unknown): void {
    page().setSetting(key, value)
  },
  onChange(handler: (values: SettingValues) => void): () => void {
    return page().onSettings(handler)
  },
}
