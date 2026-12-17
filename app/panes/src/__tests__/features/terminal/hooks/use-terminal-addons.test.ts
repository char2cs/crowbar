import { describe, expect, it, vi } from 'vitest'
import type { Terminal } from '@xterm/xterm'
import { createTerminalAddons } from '@/features/terminal/hooks/use-terminal-addons'

describe('createTerminalAddons', () => {
  it('loads every addon into the terminal and hands back the ones callers use', () => {
    const loadAddon = vi.fn()
    const addons = createTerminalAddons({ loadAddon } as unknown as Terminal)

    expect(loadAddon).toHaveBeenCalledTimes(4)
    expect(loadAddon).toHaveBeenCalledWith(addons.fitAddon)
    expect(loadAddon).toHaveBeenCalledWith(addons.searchAddon)
    expect(loadAddon).toHaveBeenCalledWith(addons.serializeAddon)
    expect(Object.keys(addons).sort()).toEqual(['fitAddon', 'searchAddon', 'serializeAddon'])
  })
})
