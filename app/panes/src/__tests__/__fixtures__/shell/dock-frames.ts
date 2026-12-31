import { vi } from 'vitest'
import { enterShell } from '@/__tests__/__fixtures__/shell/in-shell'
import { setPointer } from '@/__tests__/__fixtures__/shell/set-pointer'

const PAGE_HEIGHT = 800
const BOX_TOP = 700

export function hearDockRooms(): () => number[] {
  setPointer('coarse')
  vi.stubGlobal('innerHeight', PAGE_HEIGHT)
  vi.spyOn(HTMLElement.prototype, 'offsetHeight', 'get').mockReturnValue(PAGE_HEIGHT - BOX_TOP)
  vi.spyOn(HTMLElement.prototype, 'offsetTop', 'get').mockReturnValue(BOX_TOP)
  const post = vi.spyOn(enterShell(), 'post')
  return () =>
    post.mock.calls
      .map(([text]) => JSON.parse(text) as { kind: string; height: number })
      .filter((frame) => frame.kind === 'pane.setDock')
      .map((frame) => frame.height)
}
