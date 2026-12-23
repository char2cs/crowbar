import { afterEach, describe, expect, it } from 'vitest'
import { startSettingsStorageSync } from '@/features/settings/lib/storage/settings-storage-sync'
import { getDefaultSetting, useSettingsStore } from '@/features/settings/stores/settings-store'

const written = (key: string, value: unknown) =>
  window.dispatchEvent(
    new StorageEvent('storage', {
      key,
      newValue: value === null ? null : JSON.stringify(value),
    }),
  )

let stop: (() => void) | undefined
afterEach(() => {
  stop?.()
  useSettingsStore.setState((s) => {
    s.settings.compactFoldersInFileTree = getDefaultSetting('compactFoldersInFileTree')
  })
})

describe('startSettingsStorageSync', () => {
  it('takes a setting another webview saved, and its default once removed there', () => {
    stop = startSettingsStorageSync()
    const flipped = !getDefaultSetting('compactFoldersInFileTree')
    written('crowbar:settings:compactFoldersInFileTree', flipped)
    expect(useSettingsStore.getState().settings.compactFoldersInFileTree).toBe(flipped)

    written('crowbar:settings:compactFoldersInFileTree', null)
    expect(useSettingsStore.getState().settings.compactFoldersInFileTree).toBe(
      getDefaultSetting('compactFoldersInFileTree'),
    )
  })

  it('ignores keys that are not settings, and stops when stopped', () => {
    stop = startSettingsStorageSync()
    written('crowbar:settings:notASetting', true)
    written('crowbar.hosts', { hosts: [] })
    stop()
    written(
      'crowbar:settings:compactFoldersInFileTree',
      !getDefaultSetting('compactFoldersInFileTree'),
    )
    expect(useSettingsStore.getState().settings.compactFoldersInFileTree).toBe(
      getDefaultSetting('compactFoldersInFileTree'),
    )
  })
})
