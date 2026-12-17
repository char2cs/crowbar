import type { SettingSearchRecord } from '@/features/settings/types/setting-search-record'

export class SettingsSearchIndexCache {
  private records: SettingSearchRecord[] | null = null

  peek(): SettingSearchRecord[] | null {
    return this.records
  }

  async load(): Promise<SettingSearchRecord[]> {
    const { settingsSearchIndex } = await import('@/features/settings/config/search-index')
    this.records = settingsSearchIndex
    return settingsSearchIndex
  }
}
