import type { Settings } from '@/features/settings/types/settings'

export class SettingsInitialization {
  private promise: Promise<Settings> | null = null

  run(initialize: () => Promise<Settings>): Promise<Settings> {
    this.promise ??= initialize()
    return this.promise
  }
}
