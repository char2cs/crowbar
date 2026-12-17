import { renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'

const drop = vi.hoisted(() => ({ handler: null as null | ((paths: string[]) => void) }))
vi.mock('@/features/file-system/lib/tauri-file-drop', () => ({
  useTauriFileDrop: (_ref: unknown, handler: (paths: string[]) => void) => {
    drop.handler = handler
  },
}))

import { useTerminalFileDrop } from '@/features/terminal/hooks/use-terminal-file-drop'

describe('useTerminalFileDrop', () => {
  beforeEach(() => {
    drop.handler = null
  })

  it('types the dropped paths into the shell and focuses the terminal', () => {
    const write = vi.fn()
    const focus = vi.fn()
    renderHook(() => useTerminalFileDrop({ current: null }, write, focus))
    drop.handler?.(['/Users/test/My Image.png'])
    expect(write).toHaveBeenCalledExactlyOnceWith('"/Users/test/My Image.png" ', 'file-drop')
    expect(focus).toHaveBeenCalledOnce()
  })

  it('ignores a drop that carries no usable path', () => {
    const write = vi.fn()
    const focus = vi.fn()
    renderHook(() => useTerminalFileDrop({ current: null }, write, focus))
    drop.handler?.(['https://example.com'])
    expect(write).not.toHaveBeenCalled()
    expect(focus).not.toHaveBeenCalled()
  })
})
