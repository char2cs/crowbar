import { describe, expect, it, vi } from 'vitest'
import type { Terminal } from '@xterm/xterm'
import { createTerminalAddons } from '@/features/terminal/hooks/addon/use-terminal-addons'

describe('createTerminalAddons', () => {
  it.each([{ addonCount: 4, keys: ['fitAddon', 'searchAddon', 'serializeAddon'] }])(
    'loads every addon into the terminal and hands back the ones callers use',
    ({ addonCount, keys }) => {
      const loadAddon = vi.fn()
      const addons = createTerminalAddons({ loadAddon } as unknown as Terminal)

      expect(loadAddon).toHaveBeenCalledTimes(addonCount)
      expect(loadAddon).toHaveBeenCalledWith(addons.fitAddon)
      expect(loadAddon).toHaveBeenCalledWith(addons.searchAddon)
      expect(loadAddon).toHaveBeenCalledWith(addons.serializeAddon)
      expect(Object.keys(addons).sort()).toEqual(keys)
    },
  )
})
