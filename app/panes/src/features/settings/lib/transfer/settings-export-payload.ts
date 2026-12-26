import type { Settings } from '@/features/settings/types/settings'

export interface SettingsExportPayload {
  format: 'crowbar.settings'
  version: 1
  exportedAt: string
  settings: Settings
}
