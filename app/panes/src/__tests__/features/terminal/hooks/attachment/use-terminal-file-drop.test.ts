import { renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'

const drop = vi.hoisted(() => ({ handler: null as null | ((paths: string[]) => void) }))
vi.mock('@/features/file-system/lib/tauri-file-drop', () => ({
  useTauriFileDrop: (_ref: unknown, handler: (paths: string[]) => void) => {
    drop.handler = handler
  },
}))

import { useTerminalFileDrop } from '@/features/terminal/hooks/attachment/use-terminal-file-drop'

describe('useTerminalFileDrop', () => {
  beforeEach(() => {
    drop.handler = null
  })

  it.each([
    {
      name: 'types the dropped paths into the shell and focuses the terminal',
      paths: ['/Users/test/My Image.png'],
      written: ['"/Users/test/My Image.png" ', 'file-drop'],
    },
    {
      name: 'ignores a drop that carries no usable path',
      paths: ['https://example.com'],
      written: null,
    },
  ])('$name', ({ paths, written }) => {
    const write = vi.fn()
    const focus = vi.fn()
    renderHook(() => useTerminalFileDrop({ current: null }, write, focus))
    drop.handler?.(paths)
    if (written === null) {
      expect(write).not.toHaveBeenCalled()
      expect(focus).not.toHaveBeenCalled()
      return
    }
    expect(write).toHaveBeenCalledExactlyOnceWith(...written)
    expect(focus).toHaveBeenCalledOnce()
  })
})
