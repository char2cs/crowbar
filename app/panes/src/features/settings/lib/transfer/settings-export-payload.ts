import type { Settings } from '@/features/settings/types/state/settings'

export interface SettingsExportPayload {
  format: 'crowbar.settings'
  version: 1
  exportedAt: string
  settings: Settings
}
